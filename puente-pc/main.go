// IPTVStar - Puente para el PC
// Sirve la app en tu red de casa y reenvía los canales http:// al navegador.
package main

import (
	"bufio"
	_ "embed"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"os"
	"strings"
	"time"
)

//go:embed web/index.html
var indexHTML string

//go:embed web/manifest.webmanifest
var manifest []byte

//go:embed web/icon.svg
var iconSVG []byte

//go:embed web/icon-192.png
var icon192 []byte

//go:embed web/icon-512.png
var icon512 []byte

const ua = "VLC/3.0.20 LibVLC/3.0.20"

var client = &http.Client{
	Transport: &http.Transport{
		Proxy:                 http.ProxyFromEnvironment,
		ResponseHeaderTimeout: 25 * time.Second,
		IdleConnTimeout:       60 * time.Second,
		MaxIdleConnsPerHost:   8,
	},
}

func cors(w http.ResponseWriter) {
	h := w.Header()
	h.Set("Access-Control-Allow-Origin", "*")
	h.Set("Access-Control-Allow-Methods", "GET, HEAD, OPTIONS")
	h.Set("Access-Control-Allow-Headers", "Range, Content-Type")
	h.Set("Access-Control-Expose-Headers", "Content-Length, Content-Range, Content-Type")
}

func txt(w http.ResponseWriter, code int, msg string) {
	cors(w)
	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	w.WriteHeader(code)
	io.WriteString(w, msg)
}

func handler(w http.ResponseWriter, r *http.Request) {
	if r.Method == http.MethodOptions {
		cors(w)
		w.WriteHeader(204)
		return
	}
	if target := r.URL.Query().Get("url"); target != "" {
		proxy(w, r, target)
		return
	}
	switch r.URL.Path {
	case "/", "/index.html":
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.Header().Set("Cache-Control", "no-cache")
		io.WriteString(w, strings.Replace(indexHTML, "<head>", "<head>\n<meta name=\"iptvstar-bridge\" content=\"1\">", 1))
	case "/manifest.webmanifest":
		w.Header().Set("Content-Type", "application/manifest+json")
		w.Write(manifest)
	case "/icon.svg":
		w.Header().Set("Content-Type", "image/svg+xml")
		w.Write(iconSVG)
	case "/icon-192.png":
		w.Header().Set("Content-Type", "image/png")
		w.Write(icon192)
	case "/icon-512.png":
		w.Header().Set("Content-Type", "image/png")
		w.Write(icon512)
	case "/estado":
		txt(w, 200, "IPTVStar: puente del PC funcionando ✔")
	default:
		http.NotFound(w, r)
	}
}

func proxy(w http.ResponseWriter, r *http.Request, target string) {
	if !strings.HasPrefix(target, "http://") && !strings.HasPrefix(target, "https://") {
		txt(w, 400, "URL no válida")
		return
	}
	req, err := http.NewRequestWithContext(r.Context(), http.MethodGet, target, nil)
	if err != nil {
		txt(w, 400, "URL no válida")
		return
	}
	req.Header.Set("User-Agent", ua)
	if rg := r.Header.Get("Range"); rg != "" {
		req.Header.Set("Range", rg)
	}
	up, err := client.Do(req)
	if err != nil {
		txt(w, 502, "ERROR: no se pudo conectar con el servidor IPTV: "+err.Error())
		return
	}
	defer up.Body.Close()
	final := up.Request.URL

	if up.StatusCode >= 400 {
		b, _ := io.ReadAll(io.LimitReader(up.Body, 200))
		txt(w, up.StatusCode, fmt.Sprintf("ERROR %d del servidor IPTV (%s): %s", up.StatusCode, final.Host, b))
		return
	}

	ct := up.Header.Get("Content-Type")
	if strings.Contains(strings.ToLower(ct), "mpegurl") || strings.HasSuffix(strings.ToLower(final.Path), ".m3u8") {
		body, _ := io.ReadAll(io.LimitReader(up.Body, 20<<20))
		s := string(body)
		cors(w)
		w.Header().Set("Cache-Control", "no-cache")
		if strings.Contains(s, "#EXT-X-") {
			w.Header().Set("Content-Type", "application/vnd.apple.mpegurl")
			io.WriteString(w, rewrite(s, final))
		} else {
			if ct == "" {
				ct = "text/plain"
			}
			w.Header().Set("Content-Type", ct)
			w.Write(body)
		}
		return
	}

	cors(w)
	for _, k := range []string{"Content-Type", "Content-Length", "Content-Range", "Accept-Ranges"} {
		if v := up.Header.Get(k); v != "" {
			w.Header().Set(k, v)
		}
	}
	w.WriteHeader(up.StatusCode)
	fl, _ := w.(http.Flusher)
	buf := make([]byte, 64*1024)
	for {
		n, err := up.Body.Read(buf)
		if n > 0 {
			if _, werr := w.Write(buf[:n]); werr != nil {
				return
			}
			if fl != nil {
				fl.Flush()
			}
		}
		if err != nil {
			return
		}
	}
}

func wrap(u string, base *url.URL) string {
	ref, err := url.Parse(strings.TrimSpace(u))
	if err != nil {
		return u
	}
	return "/?url=" + url.QueryEscape(base.ResolveReference(ref).String())
}

func rewrite(s string, base *url.URL) string {
	var out strings.Builder
	sc := bufio.NewScanner(strings.NewReader(s))
	sc.Buffer(make([]byte, 1<<20), 1<<20)
	for sc.Scan() {
		l := sc.Text()
		t := strings.TrimSpace(l)
		switch {
		case t == "":
			out.WriteString(l)
		case strings.HasPrefix(t, "#"):
			if i := strings.Index(l, `URI="`); i >= 0 {
				j := strings.Index(l[i+5:], `"`)
				if j >= 0 {
					l = l[:i+5] + wrap(l[i+5:i+5+j], base) + l[i+5+j:]
				}
			}
			out.WriteString(l)
		default:
			out.WriteString(wrap(t, base))
		}
		out.WriteString("\n")
	}
	return out.String()
}

func localIPs() []string {
	var ips []string
	addrs, _ := net.InterfaceAddrs()
	for _, a := range addrs {
		if n, ok := a.(*net.IPNet); ok && !n.IP.IsLoopback() && n.IP.To4() != nil && n.IP.IsPrivate() {
			ips = append(ips, n.IP.String())
		}
	}
	return ips
}

func main() {
	port := "8090"
	if p := os.Getenv("IPTVSTAR_PUERTO"); p != "" {
		port = p
	}
	fmt.Println("==============================================")
	fmt.Println("  IPTVStar - Puente del PC")
	fmt.Println("==============================================")
	fmt.Println()
	fmt.Println("  Abre la app en la tele o en otro aparato de casa:")
	for _, ip := range localIPs() {
		fmt.Printf("     http://%s:%s\n", ip, port)
	}
	fmt.Printf("\n  En este PC:  http://localhost:%s\n", port)
	fmt.Println()
	fmt.Println("  Deja esta ventana abierta mientras veas la tele.")
	fmt.Println("  Para apagar el puente, cierra la ventana.")
	fmt.Println()
	srv := &http.Server{Addr: ":" + port, Handler: http.HandlerFunc(handler), ReadHeaderTimeout: 15 * time.Second}
	if err := srv.ListenAndServe(); err != nil {
		fmt.Println("  ERROR:", err)
		fmt.Println("  (¿Está ya abierto el puente en otra ventana?)")
		fmt.Println("\n  Pulsa Intro para cerrar.")
		bufio.NewReader(os.Stdin).ReadString('\n')
	}
}
