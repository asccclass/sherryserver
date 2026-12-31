package SherryServer

/*
  func)用途：處理靜態網頁部分
*/

import (
	"net/http"
	"os"
	"path/filepath"
	"reflect"
	"regexp"
	"strings"
)

type StaticFileServer struct {
	StaticPath string
	IndexPath  string
}

// Header struct
type Register_Header struct {
	Method string `header:"x-api-key" validate:"len=10"`
	Agent  string `header:"User-Agent"`
}

func (h StaticFileServer) FixPrefix(prefix string) string {
	prefix = regexp.MustCompile(`/*$`).ReplaceAllString(prefix, "")
	if !strings.HasPrefix(prefix, "/") {
		prefix = "/" + prefix
	}
	if prefix == "/" {
		prefix = ""
	}
	return prefix
}

// 取得Header參數
func (h StaticFileServer) GetHeader(r *http.Request, data interface{}) {
	//ValueOf returns a new Value initialized to the concrete value stored in the interface i.
	//.elem dereference
	val := reflect.ValueOf(data).Elem()
	//TypeOf returns the reflection Type that represents the dynamic type of interface i.
	//basically it is used to access the metadata of variables inside struct.
	data_type := reflect.TypeOf(data).Elem()
	header := r.Header
	//now I am iterating over all the fields in the passed struct
	for i := 0; i < val.NumField(); i++ {
		fld := val.Field(i)
		tag := data_type.Field(i).Tag.Get("header")
		//for example for the first field the above line will return x-api-key and in second iteration it wil return User-agent.
		header_data, ok := header[tag]
		if ok {
			fld.SetString(header_data[0])
		}
	}
}

func (h StaticFileServer) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	// 直接回應檔案；不寫入全域 DefaultServeMux（重複呼叫會 panic）。
	fs := http.FileServer(http.Dir(h.StaticPath))
	// 以 Join + Stat 判斷檔案是否存在；http.Dir 會自行處理 .. 與根目錄邊界。
	path := filepath.Join(h.StaticPath, filepath.Clean("/"+r.URL.Path))
	if _, err := os.Stat(path); err == nil {
		fs.ServeHTTP(w, r)
		return
	}
	if r.TLS == nil && r.Header.Get("X-Forwarded-Proto") != "https" {
		// 改為直接回傳 403 Forbidden，避免依賴可被偽造的 r.Host 導致 Open Redirect 漏洞
		http.Error(w, "HTTPS required", http.StatusForbidden)
		return
	}
	w.Header().Set("Strict-Transport-Security", "max-age=63072000; includeSubDomains")
	http.ServeFile(w, r, filepath.Join(h.StaticPath, h.IndexPath))
}

func (app *StaticFileServer) AddRouter(router *http.ServeMux) {
	fs := http.FileServer(http.Dir(app.StaticPath)) // .ServeHTTP(w, r)  // return Handler
	router.Handle("/", http.StripPrefix("/", fs))
}
