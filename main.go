package main

import (
	"embed"
	"fmt"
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

// Cloud APIs the app may call (only these, only over HTTPS).
var cloud = map[string]bool{
	"api.anthropic.com":                 true,
	"api.openai.com":                    true,
	"generativelanguage.googleapis.com": true,
}

// Proxy only to local servers (LM Studio, Unsloth, Ollama...) and the three
// cloud APIs above. It avoids CORS problems and streams the response.
func proxy(w http.ResponseWriter, r *http.Request) {
	t, err := url.Parse(r.URL.Query().Get("url"))
	if err != nil || (t.Scheme != "http" && t.Scheme != "https") ||
		!(isLocal(t.Hostname()) || (t.Scheme == "https" && cloud[strings.ToLower(t.Hostname())])) {
		http.Error(w, "destino no permitido", 403)
		return
	}
	req, _ := http.NewRequestWithContext(r.Context(), r.Method, t.String(), r.Body)
	req.ContentLength = r.ContentLength
	for _, k := range []string{"Content-Type", "Authorization", "X-Api-Key", "Anthropic-Version", "Anthropic-Dangerous-Direct-Browser-Access"} {
		if v := r.Header.Get(k); v != "" {
			req.Header.Set(k, v)
		}
	}
	c := &http.Client{}
	resp, err := c.Do(req)
	if err != nil {
		http.Error(w, err.Error(), 502)
		return
	}
	defer resp.Body.Close()
	w.Header().Set("Content-Type", resp.Header.Get("Content-Type"))
	w.Header().Set("Cache-Control", "no-cache")
	w.WriteHeader(resp.StatusCode)
	fl, _ := w.(http.Flusher)
	buf := make([]byte, 4096)
	for {
		n, err := resp.Body.Read(buf)
		if n > 0 {
			w.Write(buf[:n])
			if fl != nil {
				fl.Flush()
			}
		}
		if err != nil {
			return
		}
	}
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
