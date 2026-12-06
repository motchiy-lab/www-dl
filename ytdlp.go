package main

import (
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"strings"
)

func ytdlpHandler(w http.ResponseWriter, r *http.Request) {
	taskID := r.URL.Query().Get("id")
	if taskID == "" {
		http.Error(w, "parameter is required", http.StatusBadRequest)
		return
	}

	cleanTaskID := filepath.Base(taskID)
	if cleanTaskID != taskID || strings.Contains(taskID, "..") {
		http.Error(w, "invalid file name", http.StatusBadRequest)
		return
	}

	targetDir := filepath.Join(cfg.YtdlpDownloadDir, cleanTaskID)

	entries, err := os.ReadDir(targetDir)
	if err != nil {
		if os.IsNotExist(err) {
			http.Error(w, "task directory not found", http.StatusNotFound)
			return
		}
		http.Error(w, "failed to read directory", http.StatusInternalServerError)
		return
	}

	var targetFile string
	for _, entry := range entries {
		// ディレクトリやシンボリックリンクは除外し、通常ファイルを探す
		if entry.Type().IsRegular() {
			if targetFile != "" {
				// 想定外に複数ファイルがある場合（必要ならZIP化などに切り替える）
				http.Error(w, "multiple files found", http.StatusConflict)
				return
			}
			targetFile = entry.Name()
		}
	}

	if targetFile == "" {
		http.Error(w, "file not found", http.StatusNotFound)
		return
	}

	fullPath := filepath.Join(targetDir, targetFile)

	w.Header().Set("Content-Disposition", fmt.Sprintf("attachment; filename=%q", targetFile))
	http.ServeFile(w, r, fullPath)
}
