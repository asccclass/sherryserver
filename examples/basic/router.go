package main

import (
	"net/http"

	SherryServer "github.com/asccclass/sherryserver"
)

func NewRouter(srv *SherryServer.Server, documentRoot string) *http.ServeMux {
	router := http.NewServeMux()
	router.HandleFunc("GET /healthz", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/plain; charset=utf-8")
		_, _ = w.Write([]byte("ok\n"))
	})

	// 靜態資源（CSS、圖片、文件）
	staticfileserver := SherryServer.StaticFileServer{StaticPath: documentRoot}
	staticfileserver.AddRouter(router)

	// API 與頁面路由（Go 1.22 模式語法）
	// router.HandleFunc("GET /api/notes", GetAll)
	// router.HandleFunc("POST /api/notes", Post)
	// router.HandleFunc("GET /", HomeTemplate)
	return router
}
