package main

import (
	"fmt"
	"net/http"
	"path/filepath"
	"strings"
)

func ytdlpHandler(w http.ResponseWriter, r *http.Request) {
	task_id := r.URL.Query().Get("id")
	if task_id == "" {
		http.Error(w, "file parameter is required", http.StatusBadRequest)
		return
	}

	cleanTaskID := filepath.Base(task_id)
	if cleanTaskID != task_id || strings.Contains(task_id, "..") {
		http.Error(w, "invalid file name", http.StatusBadRequest)
		return
	}

	fullPath := filepath.Join(cfg.YtdlpDownloadDir, cleanTaskID)

	w.Header().Set("Content-Disposition", fmt.Sprintf("attachment; filename=%q", cleanTaskID))
	http.ServeFile(w, r, fullPath)
}
