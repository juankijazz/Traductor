package main

import (
	"embed"
	"fmt"
	"io"
	"io/fs"
	"net"
	"net/http"
	"net/url"
	"os/exec"
	"runtime"
	"strings"
	"time"
)

//go:embed web
var web embed.FS

func isLocal(h string) bool {
	h = strings.ToLower(h)
	return h == "localhost" || h == "127.0.0.1" || h == "::1" || h == "[::1]"
}

// Proxy only to local servers (LM Studio, Unsloth, Ollama...), avoiding CORS problems.
func proxy(w http.ResponseWriter, r *http.Request) {
	t, err := url.Parse(r.URL.Query().Get("url"))
	if err != nil || (t.Scheme != "http" && t.Scheme != "https") || !isLocal(t.Hostname()) {
		http.Error(w, "solo se permiten servidores locales", 403)
		return
	}
	req, _ := http.NewRequestWithContext(r.Context(), r.Method, t.String(), r.Body)
	for _, k := range []string{"Content-Type", "Authorization"} {
		if v := r.Header.Get(k); v != "" {
			req.Header.Set(k, v)
		}
	}
	c := &http.Client{Timeout: 30 * time.Minute}
	resp, err := c.Do(req)
	if err != nil {
		http.Error(w, err.Error(), 502)
		return
	}
	defer resp.Body.Close()
	w.Header().Set("Content-Type", resp.Header.Get("Content-Type"))
	w.WriteHeader(resp.StatusCode)
	io.Copy(w, resp.Body)
}

func main() {
	sub, _ := fs.Sub(web, "web")
	mux := http.NewServeMux()
	mux.Handle("/", http.FileServer(http.FS(sub)))
	mux.HandleFunc("/proxy", proxy)
	ln, err := net.Listen("tcp", "127.0.0.1:8765")
	if err != nil {
		ln, err = net.Listen("tcp", "127.0.0.1:0")
		if err != nil {
			panic(err)
		}
	}
	u := "http://" + ln.Addr().String() + "/"
	fmt.Println("Traductor de libros funcionando en", u)
	fmt.Println("Deja esta ventana abierta mientras traduces. Ciérrala para salir.")
	go func() {
		time.Sleep(400 * time.Millisecond)
		switch runtime.GOOS {
		case "windows":
			exec.Command("rundll32", "url.dll,FileProtocolHandler", u).Start()
		case "darwin":
			exec.Command("open", u).Start()
		default:
			exec.Command("xdg-open", u).Start()
		}
	}()
	http.Serve(ln, mux)
}
