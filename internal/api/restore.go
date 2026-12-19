package api

import (
	"archive/tar"
	"compress/gzip"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"netconfig/internal/domain"
	"os"
	"path/filepath"
	"strings"
	"syscall"

	"github.com/go-git/go-git/v5"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
)

const maxRestoreSize = 512 << 20

func (h *StorageHandler) restoreSQLite(w http.ResponseWriter, r *http.Request) {
	if !h.beginOperation("sqlite") {
		writeJSON(w, http.StatusConflict, map[string]string{"error": "Операция с SQLite уже выполняется"})
		return
	}
	defer h.endOperation("sqlite")
	directory, err := h.stageRestore(w, r, "sqlite")
	if err != nil {
		return
	}
	defer os.RemoveAll(directory)
	database := filepath.Join(directory, "netconfig.db")
	restoredDB, err := gorm.Open(sqlite.Open(database), &gorm.Config{})
	if err == nil {
		var integrity string
		err = restoredDB.Raw("PRAGMA integrity_check").Scan(&integrity).Error
		if err == nil && integrity != "ok" {
			err = fmt.Errorf("SQLite integrity check failed")
		}
	}
	var report StorageMismatchReport
	if err == nil {
		report, err = buildStorageMismatchReport(restoredDB, h.active.DataRoot)
	}
	if err == nil {
		sqlDB, dbErr := restoredDB.DB()
		if dbErr == nil {
			err = sqlDB.Close()
		} else {
			err = dbErr
		}
	}
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "База SQLite в архиве повреждена или имеет неподходящую структуру"})
		return
	}
	if err := replaceFile(h.active.DatabasePath, database, directory); err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "Не удалось заменить SQLite; прежние данные сохранены"})
		return
	}
	h.finishRestore(w, r, "sqlite", report)
}

func (h *StorageHandler) restoreGit(w http.ResponseWriter, r *http.Request) {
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
	directory, err := h.stageRestore(w, r, "git")
	if err != nil {
		return
	}
	defer os.RemoveAll(directory)
	data := filepath.Join(directory, "data")
	if _, err := git.PlainOpen(data); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "Git-репозиторий в архиве поврежден"})
		return
	}
	if h.db == nil {
		writeJSON(w, http.StatusServiceUnavailable, map[string]string{"error": "База данных недоступна для проверки соответствия"})
		return
	}
	report, err := buildStorageMismatchReport(h.db, data)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "Не удалось сформировать отчёт соответствия"})
		return
	}
	if err := replaceDirectory(h.active.DataRoot, data, directory); err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "Не удалось заменить Git; прежние данные сохранены"})
		return
	}
	h.finishRestore(w, r, "git", report)
}

func (h *StorageHandler) stageRestore(w http.ResponseWriter, r *http.Request, kind string) (string, error) {
	r.Body = http.MaxBytesReader(w, r.Body, maxRestoreSize)
	if err := r.ParseMultipartForm(16 << 20); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "Загрузите архив backup размером до 512 МиБ"})
		return "", err
	}
	file, _, err := r.FormFile("backup")
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "Файл backup не найден"})
		return "", err
	}
	defer file.Close()
	directory, err := os.MkdirTemp(filepath.Dir(h.path), ".restore-"+kind+"-*")
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "Не удалось создать временный каталог"})
		return "", err
	}
	archivePath := filepath.Join(directory, "upload.tar.gz")
	upload, err := os.OpenFile(archivePath, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0o600)
	if err == nil {
		_, err = io.Copy(upload, file)
	}
	if closeErr := upload.Close(); err == nil {
		err = closeErr
	}
	if err == nil {
		err = extractRestore(archivePath, directory, kind)
	}
	if err != nil {
		os.RemoveAll(directory)
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "Некорректный, небезопасный или неподходящий архив: " + err.Error()})
		return "", err
	}
	return directory, nil
}

func (h *StorageHandler) finishRestore(w http.ResponseWriter, r *http.Request, kind string, report StorageMismatchReport) {
	username := ""
	if user, ok := r.Context().Value(userKey{}).(domain.User); ok {
		username = user.Username
	}
	Audit(r.Context(), h.audit, "storage.restore."+kind, "success", username, "storage", "", kind+" storage restored")
	writeJSON(w, http.StatusOK, map[string]any{"restored": true, "restart_required": true, "report": report})
	if h.restart != nil {
		h.restart()
	}
}

func extractRestore(archivePath, destination, expectedKind string) error {
	file, err := os.Open(archivePath)
	if err != nil {
		return err
	}
	defer file.Close()
	compressed, err := gzip.NewReader(file)
	if err != nil {
		return err
	}
	defer compressed.Close()
	archive := tar.NewReader(compressed)
	seenDatabase, seenManifest, seenData := false, false, false
	for {
		header, err := archive.Next()
		if err == io.EOF {
			break
		}
		if err != nil {
			return err
		}
		name := filepath.Clean(filepath.FromSlash(header.Name))
		if filepath.IsAbs(name) || name == ".." || strings.HasPrefix(name, ".."+string(os.PathSeparator)) {
			return fmt.Errorf("unsafe path")
		}
		if name != "netconfig.db" && name != "manifest.json" && name != "data" && !strings.HasPrefix(name, "data"+string(os.PathSeparator)) {
			return fmt.Errorf("unexpected file %s", header.Name)
		}
		if header.Typeflag == tar.TypeSymlink || header.Typeflag == tar.TypeLink {
			return fmt.Errorf("links are forbidden")
		}
		path := filepath.Join(destination, name)
		switch header.Typeflag {
		case tar.TypeDir:
			if name == "data" {
				seenData = true
			}
			if err := os.MkdirAll(path, 0o700); err != nil {
				return err
			}
		case tar.TypeReg:
			switch {
			case name == "netconfig.db":
				seenDatabase = true
			case name == "manifest.json":
				seenManifest = true
			case strings.HasPrefix(name, "data"+string(os.PathSeparator)):
				seenData = true
			}
			if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
				return err
			}
			output, err := os.OpenFile(path, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0o600)
			if err != nil {
				return err
			}
			_, copyErr := io.Copy(output, archive)
			closeErr := output.Close()
			if copyErr != nil {
				return copyErr
			}
			if closeErr != nil {
				return closeErr
			}
		default:
			return fmt.Errorf("special files are forbidden")
		}
	}
	manifestContent, err := os.ReadFile(filepath.Join(destination, "manifest.json"))
	if err != nil {
		return fmt.Errorf("manifest is missing")
	}
	var manifest backupManifest
	if err := json.Unmarshal(manifestContent, &manifest); err != nil {
		return fmt.Errorf("invalid manifest")
	}
	if manifest.Format != 2 || manifest.Kind != expectedKind {
		return fmt.Errorf("backup type does not match restore target")
	}
	if expectedKind == "sqlite" && (!seenDatabase || !seenManifest || seenData) {
		return fmt.Errorf("invalid SQLite backup")
	}
	if expectedKind == "git" && (!seenData || !seenManifest || seenDatabase) {
		return fmt.Errorf("invalid Git backup")
	}
	return nil
}

func replaceFile(destination, source, scratch string) error {
	old := filepath.Join(scratch, "old.db")
	if err := os.Rename(destination, old); err != nil {
		return err
	}
	if err := os.Rename(source, destination); err != nil {
		_ = os.Rename(old, destination)
		return err
	}
	return nil
}

func replaceDirectory(destination, source, scratch string) error {
	return replaceDirectoryWithRename(destination, source, scratch, os.Rename)
}

func replaceDirectoryWithRename(destination, source, scratch string, rename func(string, string) error) error {
	old := filepath.Join(scratch, "old-data")
	if err := rename(destination, old); err == nil {
		if err := rename(source, destination); err != nil {
			_ = rename(old, destination)
			return err
		}
		return nil
	} else if !errors.Is(err, syscall.EBUSY) {
		return err
	}

	work, err := os.MkdirTemp(destination, ".restore-*")
	if err != nil {
		return err
	}
	preserveWork := false
	defer func() {
		if !preserveWork {
			_ = os.RemoveAll(work)
		}
	}()
	newRoot := filepath.Join(work, "new")
	if err := copyDirectory(source, newRoot); err != nil {
		return err
	}
	oldRoot := filepath.Join(work, "old")
	if err := os.Mkdir(oldRoot, 0o700); err != nil {
		return err
	}
	entries, err := os.ReadDir(destination)
	if err != nil {
		return err
	}
	for _, entry := range entries {
		if entry.Name() == filepath.Base(work) {
			continue
		}
		if err := rename(filepath.Join(destination, entry.Name()), filepath.Join(oldRoot, entry.Name())); err != nil {
			return restoreMovedEntries(destination, oldRoot, nil, rename, &preserveWork, err)
		}
	}
	newEntries, err := os.ReadDir(newRoot)
	if err != nil {
		return restoreMovedEntries(destination, oldRoot, nil, rename, &preserveWork, err)
	}
	moved := make([]string, 0, len(newEntries))
	for _, entry := range newEntries {
		if err := rename(filepath.Join(newRoot, entry.Name()), filepath.Join(destination, entry.Name())); err != nil {
			return restoreMovedEntries(destination, oldRoot, moved, rename, &preserveWork, err)
		}
		moved = append(moved, entry.Name())
	}
	return nil
}

func restoreMovedEntries(destination, oldRoot string, moved []string, rename func(string, string) error, preserveWork *bool, cause error) error {
	for _, name := range moved {
		if err := os.RemoveAll(filepath.Join(destination, name)); err != nil {
			*preserveWork = true
			return fmt.Errorf("replace mounted directory: %w (cleanup failed: %v)", cause, err)
		}
	}
	entries, err := os.ReadDir(oldRoot)
	if err != nil {
		*preserveWork = true
		return fmt.Errorf("replace mounted directory: %w (rollback failed: %v)", cause, err)
	}
	for _, entry := range entries {
		if err := rename(filepath.Join(oldRoot, entry.Name()), filepath.Join(destination, entry.Name())); err != nil {
			*preserveWork = true
			return fmt.Errorf("replace mounted directory: %w (rollback failed: %v)", cause, err)
		}
	}
	return cause
}

func copyDirectory(source, destination string) error {
	return filepath.WalkDir(source, func(path string, entry os.DirEntry, walkErr error) error {
		if walkErr != nil {
			return walkErr
		}
		relative, err := filepath.Rel(source, path)
		if err != nil {
			return err
		}
		target := filepath.Join(destination, relative)
		info, err := entry.Info()
		if err != nil {
			return err
		}
		if entry.IsDir() {
			return os.MkdirAll(target, info.Mode().Perm())
		}
		if !info.Mode().IsRegular() {
			return fmt.Errorf("unsupported file type in restore: %s", path)
		}
		input, err := os.Open(path)
		if err != nil {
			return err
		}
		defer input.Close()
		output, err := os.OpenFile(target, os.O_CREATE|os.O_EXCL|os.O_WRONLY, info.Mode().Perm())
		if err != nil {
			return err
		}
		_, copyErr := io.Copy(output, input)
		closeErr := output.Close()
		if copyErr != nil {
			return copyErr
		}
		return closeErr
	})
}
