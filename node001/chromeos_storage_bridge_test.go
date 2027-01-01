package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestHandleStorageManifestIngress_GET(t *testing.T) {
	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/api/storage/manifest", nil)
	handleStorageManifestIngress(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200 OK, got %d", rec.Code)
	}

	var resp StorageManifestResponse
	if err := json.Unmarshal(rec.Body.Bytes(), &resp); err != nil {
		t.Fatalf("invalid json response: %v", err)
	}
	if resp.DrivePath != "/mnt/chromeos/GoogleDrive/MyDrive" {
		t.Fatalf("unexpected drive_path: %s", resp.DrivePath)
	}
	if resp.DownloadsPath != "/mnt/chromeos/MyFiles/Downloads" {
		t.Fatalf("unexpected downloads_path: %s", resp.DownloadsPath)
	}
}

func TestHandleStorageManifestIngress_MethodNotAllowed(t *testing.T) {
	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodPost, "/api/storage/manifest", nil)
	handleStorageManifestIngress(rec, req)

	if rec.Code != http.StatusMethodNotAllowed {
		t.Fatalf("expected 405 Method Not Allowed, got %d", rec.Code)
	}
}
