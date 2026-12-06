package main

import (
	"fmt"
	"net/http"
	"path/filepath"
	"strings"
)

func ytdlpHandler(w http.ResponseWriter, r *http.Request) {
	// 例: /ytdlp?id=report.pdf のように受け取る
	name := r.URL.Query().Get("id")
	if name == "" {
		http.Error(w, "file parameter is required", http.StatusBadRequest)
		return
	}

	// パストラバーサル（../ などで親ディレクトリへ抜ける攻撃）を防ぐためファイル名のみに制限
	cleanName := filepath.Base(name)
	if cleanName != name || strings.Contains(name, "..") {
		http.Error(w, "invalid file name", http.StatusBadRequest)
		return
	}

	fullPath := filepath.Join(cfg.YtdlpDownloadDir, cleanName)

	// ブラウザにダウンロードさせるヘッダを設定
	w.Header().Set("Content-Disposition", fmt.Sprintf("attachment; filename=%q", cleanName))
	http.ServeFile(w, r, fullPath)
}
