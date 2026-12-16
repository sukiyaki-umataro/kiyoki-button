// きよき一瓢ボタン（Go版）
//
// Spring Boot 版（src/main/java）の移植じゃ。
//
// 構成：
//   - テンプレート・CSS・画像・ゲーム（stack.html）はバイナリに埋め込む（起動時にディスクを読まずに済む）。
//   - 音声ファイル（mp3）は実行時に AUDIO_DIR（既定: ./static/audio）から読む。
//     Go の embed は「、」「・」「！」などを含むファイル名を黙って除外するため、埋め込まぬ。
package main

import (
	"embed"
	"encoding/json"
	"html/template"
	"io/fs"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

//go:embed static/images static/styles.css templates game
var assets embed.FS

type buttonPage struct {
	AudioJSON template.JS // JavaScript の配列として埋め込む（json.Marshal は < > & をエスケープするので安全）
}

func main() {
	audioDir := os.Getenv("AUDIO_DIR")
	if audioDir == "" {
		audioDir = filepath.Join("static", "audio")
	}

	buttonTmpl := template.Must(template.ParseFS(assets, "templates/button.html"))
	linkTmpl := template.Must(template.ParseFS(assets, "templates/link.html"))

	// 音声ファイル一覧（拡張子を除いた名前）。Java 版と同じ仕様。
	audioNames, err := listAudioNames(audioDir)
	if err != nil {
		log.Fatalf("音声フォルダの読み込みに失敗（%s）: %v", audioDir, err)
	}
	audioJSON, err := json.Marshal(audioNames)
	if err != nil {
		log.Fatalf("JSON 変換に失敗: %v", err)
	}
	page := buttonPage{AudioJSON: template.JS(audioJSON)}

	staticFS, err := fs.Sub(assets, "static")
	if err != nil {
		log.Fatal(err)
	}

	mux := http.NewServeMux()
	mux.HandleFunc("GET /{$}", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		if err := buttonTmpl.Execute(w, page); err != nil {
			log.Printf("テンプレート描画に失敗: %v", err)
		}
	})
	mux.HandleFunc("GET /link", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		if err := linkTmpl.Execute(w, nil); err != nil {
			log.Printf("テンプレート描画に失敗: %v", err)
		}
	})
	// 投票箱タワー（1ファイルの完成版ゲーム）を埋め込みから配信
	gameFS, err := fs.Sub(assets, "game")
	if err != nil {
		log.Fatal(err)
	}
	mux.HandleFunc("GET /stack", func(w http.ResponseWriter, r *http.Request) {
		http.ServeFileFS(w, r, gameFS, "stack.html")
	})
	// 音声ファイルはディスクから配信
	mux.Handle("GET /audio/", http.StripPrefix("/audio/", http.FileServer(http.Dir(audioDir))))
	// styles.css・images は埋め込みから配信
	mux.Handle("GET /", http.FileServer(http.FS(staticFS)))

	port := os.Getenv("PORT") // Azure App Service が指定するポート
	if port == "" {
		port = "8080"
	}
	addr := ":" + port
	log.Printf("起動: http://localhost%s（音声: %s）", addr, audioDir)
	log.Fatal(http.ListenAndServe(addr, mux))
}

// listAudioNames は音声フォルダ内の .mp3 を探し、拡張子を除いた名前を返す。
func listAudioNames(dir string) ([]string, error) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil, err
	}
	names := []string{}
	for _, e := range entries {
		if e.IsDir() || !strings.HasSuffix(e.Name(), ".mp3") {
			continue
		}
		names = append(names, strings.TrimSuffix(e.Name(), ".mp3"))
	}
	sort.Strings(names)
	return names, nil
}
