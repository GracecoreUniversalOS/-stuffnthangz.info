package main

import (
	"encoding/json"
	"net/http"
	"os"
	"path/filepath"
	"time"
)

type StorageManifestResponse struct {
	SubstrateState   string   `json:"substrate_state"`
	DriveMounted     bool     `json:"drive_mounted"`
	DownloadsMounted bool     `json:"downloads_mounted"`
	DrivePath        string   `json:"drive_path"`
	DownloadsPath    string   `json:"downloads_path"`
	DiscoveredFiles  []string `json:"discovered_files"`
	Timestamp        int64    `json:"timestamp"`
}

func handleStorageManifestIngress(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, `{"error":"method not allowed"}`, http.StatusMethodNotAllowed)
		return
	}

	drivePath := "/mnt/chromeos/GoogleDrive/MyDrive"
	downloadsPath := "/mnt/chromeos/MyFiles/Downloads"

	_, driveErr := os.Stat(drivePath)
	_, dlErr := os.Stat(downloadsPath)

	files := make([]string, 0, 15)
	if driveErr == nil {
		_ = filepath.Walk(drivePath, func(path string, info os.FileInfo, err error) error {
			if len(files) >= 15 {
				return filepath.SkipAll
			}
			if err == nil && !info.IsDir() {
				files = append(files, path)
			}
			return nil
		})
	}

	resp := StorageManifestResponse{
		SubstrateState:   "TRI_RUNTIME_CHROMEOS_BRIDGE_ACTIVE // SKIPALL_OPTIMIZED // (0 != empty_set)",
		DriveMounted:     driveErr == nil,
		DownloadsMounted: dlErr == nil,
		DrivePath:        drivePath,
		DownloadsPath:    downloadsPath,
		DiscoveredFiles:  files,
		Timestamp:        time.Now().Unix(),
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	_ = json.NewEncoder(w).Encode(resp)
}
