package server

import (
	"context"
	_ "embed"
	"net/http"

	"github.com/Panda17TK/WoLTools/internal/remote"
)

//go:embed index.html
var indexHTML []byte

// Deps はサーバが必要とする依存(I/Oは外から注入しテスト可能にする)。
type Deps struct {
	Wake       func() error
	Shutdowner remote.Shutdowner
}

// New はルーティング済みのhttp.Handlerを返す。
func New(d Deps) http.Handler {
	mux := http.NewServeMux()

	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/" {
			http.NotFound(w, r)
			return
		}
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		_, _ = w.Write(indexHTML)
	})

	mux.HandleFunc("/wake", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
			return
		}
		if err := d.Wake(); err != nil {
			http.Error(w, "wake failed: "+err.Error(), http.StatusInternalServerError)
			return
		}
		_, _ = w.Write([]byte("マジックパケット送信完了(起動確認は別途pingで)"))
	})

	mux.HandleFunc("/shutdown", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
			return
		}
		if err := d.Shutdowner.Shutdown(context.Background()); err != nil {
			http.Error(w, "shutdown failed: "+err.Error(), http.StatusBadGateway)
			return
		}
		_, _ = w.Write([]byte("シャットダウン要求を送信しました"))
	})

	mux.HandleFunc("/abort", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
			return
		}
		if err := d.Shutdowner.Abort(context.Background()); err != nil {
			http.Error(w, "abort failed: "+err.Error(), http.StatusBadGateway)
			return
		}
		_, _ = w.Write([]byte("シャットダウンを中止しました"))
	})

	return mux
}
