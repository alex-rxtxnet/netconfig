package api

import (
	"archive/tar"
	"compress/gzip"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"netconfig/internal/domain"
	"os"
	"path/filepath"
	"time"
)

type backupManifest struct {
	Format    int       `json:"format"`
	Kind      string    `json:"kind"`
	CreatedAt time.Time `json:"created_at"`
}

func newBackupManifest(kind string) ([]byte, error) {
	return json.MarshalIndent(backupManifest{Format: 2, Kind: kind, CreatedAt: time.Now().UTC()}, "", "  ")
}

func (h *StorageHandler) backupSQLite(w http.ResponseWriter, r *http.Request) {
	if h.db == nil {
		writeJSON(w, http.StatusServiceUnavailable, map[string]string{"error": "База данных недоступна"})
		return
	}
	if !h.beginOperation("sqlite") {
		writeJSON(w, http.StatusConflict, map[string]string{"error": "Операция с SQLite уже выполняется"})
		return
	}
	defer h.endOperation("sqlite")
	directory, err := os.MkdirTemp(filepath.Dir(h.path), ".backup-sqlite-*")
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "Не удалось создать временный каталог резервной копии"})
		return
	}
	defer os.RemoveAll(directory)
	databaseCopy := filepath.Join(directory, "netconfig.db")
	if err := h.db.WithContext(r.Context()).Exec("VACUUM INTO ?", databaseCopy).Error; err != nil {
		log.Printf("storage SQLite backup copy failed: %v", err)
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "Не удалось создать согласованную копию SQLite"})
		return
	}
	manifest, err := newBackupManifest("sqlite")
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "Не удалось создать manifest"})
		return
	}
	archivePath := filepath.Join(directory, "backup.tar.gz")
	if err := createSQLiteArchive(archivePath, databaseCopy, manifest); err != nil {
		log.Printf("storage SQLite backup archive failed: %v", err)
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "Не удалось упаковать резервную копию SQLite"})
		return
	}
	h.serveBackup(w, r, archivePath, "sqlite", "SQLite backup downloaded")
}

func (h *StorageHandler) backupGit(w http.ResponseWriter, r *http.Request) {
	if !h.beginOperation("git") {
		writeJSON(w, http.StatusConflict, map[string]string{"error": "Операция с Git уже выполняется"})
		return
	}
	defer h.endOperation("git")
	if h.gitWrites == nil {
		writeJSON(w, http.StatusConflict, map[string]string{"error": "Блокировка записи снимков недоступна"})
		return
	}
	h.gitWrites.Lock()
	defer h.gitWrites.Unlock()
	directory, err := os.MkdirTemp(filepath.Dir(h.path), ".backup-git-*")
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "Не удалось создать временный каталог резервной копии"})
		return
	}
	defer os.RemoveAll(directory)
	manifest, err := newBackupManifest("git")
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "Не удалось создать manifest"})
		return
	}
	archivePath := filepath.Join(directory, "backup.tar.gz")
	if err := createGitArchive(archivePath, manifest, h.active.DataRoot); err != nil {
		log.Printf("storage Git backup archive failed: %v", err)
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "Не удалось упаковать резервную копию Git"})
		return
	}
	h.serveBackup(w, r, archivePath, "git", "Git backup downloaded")
}

func (h *StorageHandler) serveBackup(w http.ResponseWriter, r *http.Request, archivePath, kind, auditDetails string) {
	username := ""
	if current, ok := r.Context().Value(userKey{}).(domain.User); ok {
		username = current.Username
	}
	Audit(r.Context(), h.audit, "storage.backup."+kind, "success", username, "storage", "", auditDetails)
	w.Header().Set("Content-Type", "application/gzip")
	w.Header().Set("Content-Disposition", fmt.Sprintf(`attachment; filename="netconfig-%s-%s.tar.gz"`, kind, time.Now().UTC().Format("20060102-150405")))
	http.ServeFile(w, r, archivePath)
}

func createSQLiteArchive(archivePath, databasePath string, manifest []byte) error {
	file, err := os.OpenFile(archivePath, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0o600)
	if err != nil {
		return err
	}
	compressed := gzip.NewWriter(file)
	archive := tar.NewWriter(compressed)
	if err := addArchiveFile(archive, "netconfig.db", databasePath); err != nil {
		return closeArchiveOnError(file, compressed, archive, err)
	}
	if err := writeArchiveManifest(archive, manifest); err != nil {
		return closeArchiveOnError(file, compressed, archive, err)
	}
	return closeArchive(file, compressed, archive)
}

func createGitArchive(archivePath string, manifest []byte, dataRoot string) error {
	file, err := os.OpenFile(archivePath, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0o600)
	if err != nil {
		return err
	}
	compressed := gzip.NewWriter(file)
	archive := tar.NewWriter(compressed)
	if err := writeArchiveManifest(archive, manifest); err != nil {
		return closeArchiveOnError(file, compressed, archive, err)
	}
	if err := filepath.Walk(dataRoot, func(path string, info os.FileInfo, walkErr error) error {
		if walkErr != nil {
			return walkErr
		}
		if path == dataRoot {
			return nil
		}
		if info.Mode()&os.ModeSymlink != 0 {
			return nil
		}
		relative, err := filepath.Rel(dataRoot, path)
		if err != nil {
			return err
		}
		name := "data/" + filepath.ToSlash(relative)
		if info.IsDir() {
			return archive.WriteHeader(&tar.Header{Name: name + "/", Typeflag: tar.TypeDir, Mode: 0o700, ModTime: info.ModTime()})
		}
		if !info.Mode().IsRegular() {
			return nil
		}
		return addArchiveFile(archive, name, path)
	}); err != nil {
		return closeArchiveOnError(file, compressed, archive, err)
	}
	return closeArchive(file, compressed, archive)
}

func writeArchiveManifest(archive *tar.Writer, manifest []byte) error {
	if err := archive.WriteHeader(&tar.Header{Name: "manifest.json", Mode: 0o600, Size: int64(len(manifest)), ModTime: time.Now().UTC()}); err != nil {
		return err
	}
	_, err := archive.Write(manifest)
	return err
}

func closeArchive(file *os.File, compressed *gzip.Writer, archive *tar.Writer) error {
	if err := archive.Close(); err != nil {
		_ = compressed.Close()
		_ = file.Close()
		return err
	}
	if err := compressed.Close(); err != nil {
		_ = file.Close()
		return err
	}
	return file.Close()
}

func closeArchiveOnError(file *os.File, compressed *gzip.Writer, archive *tar.Writer, cause error) error {
	_ = archive.Close()
	_ = compressed.Close()
	_ = file.Close()
	return cause
}

func addArchiveFile(archive *tar.Writer, name, path string) error {
	file, err := os.Open(path)
	if err != nil {
		return err
	}
	defer file.Close()
	info, err := file.Stat()
	if err != nil {
		return err
	}
	if err := archive.WriteHeader(&tar.Header{Name: name, Mode: 0o600, Size: info.Size(), ModTime: info.ModTime()}); err != nil {
		return err
	}
	_, err = io.Copy(archive, file)
	return err
}
