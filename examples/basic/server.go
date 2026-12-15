package main

import (
	"log"
	"os"

	SherryServer "github.com/asccclass/sherryserver"
	"github.com/joho/godotenv"
)

func main() {
	// 先載入設定，再決定傳給 NewServer 的連接埠與目錄；系統環境變數優先。
	if err := godotenv.Load("envfile"); err != nil {
		log.Fatal(err)
	}
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}
	documentRoot := os.Getenv("DocumentRoot")
	if documentRoot == "" {
		documentRoot = "www/html"
	}
	templateRoot := os.Getenv("TemplateRoot")
	if templateRoot == "" {
		templateRoot = "www/template"
	}

	srv, err := SherryServer.NewServer(":"+port, documentRoot, templateRoot)
	if err != nil {
		log.Fatal(err)
	}
	router := NewRouter(srv, documentRoot)
	srv.Server.Handler = router // 若要自訂跨來源保護，可在此包裝 handler
	srv.Start()
}
