package api

import (
	"os"
	"regexp"
	"sort"
	"strings"

	"gorm.io/gorm"
)

var deviceDirectoryID = regexp.MustCompile(`^[A-Za-z0-9_-]+$`)

type StorageMismatchReport struct {
	DevicesWithoutGit []string `json:"devices_without_git"`
	GitWithoutDevices []string `json:"git_without_devices"`
}

func buildStorageMismatchReport(db *gorm.DB, dataRoot string) (StorageMismatchReport, error) {
	report := StorageMismatchReport{DevicesWithoutGit: []string{}, GitWithoutDevices: []string{}}
	var deviceIDs []string
	if err := db.Raw("SELECT id FROM device_models").Scan(&deviceIDs).Error; err != nil {
		return report, err
	}
	entries, err := os.ReadDir(dataRoot)
	if err != nil {
		return report, err
	}
	devices := make(map[string]bool, len(deviceIDs))
	gitDevices := map[string]bool{}
	for _, id := range deviceIDs {
		devices[id] = true
	}
	for _, entry := range entries {
		name := entry.Name()
		if !entry.IsDir() || strings.HasPrefix(name, ".") || !deviceDirectoryID.MatchString(name) {
			continue
		}
		gitDevices[name] = true
	}
	for id := range devices {
		if !gitDevices[id] {
			report.DevicesWithoutGit = append(report.DevicesWithoutGit, id)
		}
	}
	for id := range gitDevices {
		if !devices[id] {
			report.GitWithoutDevices = append(report.GitWithoutDevices, id)
		}
	}
	sort.Strings(report.DevicesWithoutGit)
	sort.Strings(report.GitWithoutDevices)
	return report, nil
}
