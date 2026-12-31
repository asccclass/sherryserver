package SherryPages

import (
	"bytes"
	"encoding/json"
	"fmt"
	"github.com/Masterminds/sprig/v3"
	"github.com/asccclass/sherrytime"
	"html/template"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"strings"
)

// 將jsonData string 轉成 data interface
func (app *Page) convertString2Interface(jsonData, templateName string) (interface{}, error) {
	var data interface{} // 解析 JSON 數據
	if jsonData != "" {
		if err := json.Unmarshal([]byte(jsonData), &data); err != nil {
			return data, fmt.Errorf("String to JSON 解析錯誤: %v", err)
		}
		// 確保 data 是一個 map[string]interface{}
		if dataMap, ok := data.(map[string]interface{}); ok {
			newMap := map[string]string{"menu": templateName} // 新增的 map
			for key, value := range newMap {                  // 將 newMap 中的元素追加到 dataMap 中
				dataMap[key] = value
			}
			data = dataMap
		} else { // [{...}]
			data = map[string]string{"menu": templateName, "vals": jsonData}
			app.Srv.Logger.Info("JSON 解析錯誤type")
		}
	} else {
		data = map[string]string{"menu": templateName}
	}
	return data, nil
}

// 輸出Element元件
func (app *Page) ProcessElementTemplate(jsonData string, tpls []string) (string, error) {
	if len(tpls) == 0 {
		return "", fmt.Errorf("沒有樣板名稱")
	}
	data, err := app.convertString2Interface(jsonData, tpls[0]) // 解析 JSON 數據
	paths := make([]string, len(tpls))
	for i, name := range tpls {
		// 以 Join + Rel 邊界檢查組路徑，不依賴 app.Path 是否帶尾斜線，
		// 並拒絕 ../ 逃出模板根目錄。
		p := filepath.Join(app.Path, name)
		rel, err := filepath.Rel(app.Path, p)
		if err != nil || rel == ".." || strings.HasPrefix(rel, ".."+string(filepath.Separator)) {
			return "", fmt.Errorf("樣板路徑逃出模板根目錄: %s", name)
		}
		paths[i] = p
	}
	// 創建並解析模板
	tmpl := template.New(tpls[0]).
		Funcs(sprig.FuncMap()).Funcs(app.funcs)
	tmpl, err = tmpl.ParseFiles(paths...)
	if err != nil {
		return "", fmt.Errorf("模板解析錯誤: %v", err)
	}

	// 執行模板
	var buf bytes.Buffer
	if err := tmpl.Execute(&buf, data); err != nil {
		return "", fmt.Errorf("模板執行錯誤: %s", err.Error())
	}
	return buf.String(), nil
}

// 輸出畫面
func (app *Page) PrintPage(p, pageName string, w http.ResponseWriter) {
	pages := []string{pageName + ".tpl"}
	// 僅處理已知樣板：主樣板與其 -sidebar.tpl，不再每次請求遍歷全目錄。
	if _, err := os.Stat(filepath.Join(app.Path, pages[0]+"-sidebar.tpl")); err == nil {
		pages = append(pages, pages[0]+"-sidebar.tpl")
	}

	s, err := app.ProcessElementTemplate(p, pages)
	if err != nil {
		w.WriteHeader(http.StatusNotFound)
		fmt.Fprintf(w, "Page %s not found", pageName)
		return
	}
	fmt.Fprint(w, s)
}

var validPageName = regexp.MustCompile(`^[A-Za-z0-9_-]+$`)

// resolvePagePath 用 Join + Rel 檢查路徑仍在 app.Path 內，避免 ../ 穿越。
func (app *Page) resolvePagePath(page, ext string) (string, error) {
	target := filepath.Join(app.Path, page+ext)
	rel, err := filepath.Rel(app.Path, target)
	if err != nil || rel == ".." || strings.HasPrefix(rel, ".."+string(filepath.Separator)) {
		return "", fmt.Errorf("page path escapes template root")
	}
	return target, nil
}

// /www/{pageName}
func (app *Page) LoadPageFromWeb(w http.ResponseWriter, r *http.Request) {
	st := sherrytime.NewSherryTime("Asia/Taipei", "-") // Initial
	page := r.PathValue("pageName")
	if page == "" {
		w.WriteHeader(http.StatusNotFound)
		fmt.Fprintf(w, "Page name is empty or not found(%s)", st.Now())
		return
	}
	if !validPageName.MatchString(page) {
		w.WriteHeader(http.StatusBadRequest)
		fmt.Fprintf(w, "Invalid page name")
		return
	}
	var p []byte
	jsonPath, err := app.resolvePagePath(page, ".json")
	if err != nil {
		w.WriteHeader(http.StatusBadRequest)
		fmt.Fprintf(w, "Invalid page name")
		return
	}
	if _, err := os.Stat(jsonPath); err == nil { // 存在才讀取資料內容 *.json
		p, err = os.ReadFile(jsonPath)
		if err != nil {
			fmt.Fprintf(w, "Content error")
		}
	}
	app.PrintPage(string(p), page, w)
}
