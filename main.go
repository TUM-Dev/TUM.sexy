// Command tum.sexy serves tum.sexy and redirects its subdomains.
package main

import (
	"bytes"
	"crypto/sha256"
	"embed"
	"flag"
	"fmt"
	"html/template"
	"io"
	"io/fs"
	"log"
	"mime"
	"net"
	"net/http"
	"strings"
	"time"

	"github.com/TUM-Dev/TUM.sexy/redirect"
	"github.com/klauspost/compress/gzhttp"
)

var (
	//go:embed css fonts img js pret favicon.png opensearchdescription.xml
	public embed.FS
	//go:embed tpl
	templates embed.FS
)

func main() {
	addr := flag.String("addr", ":80", "address to listen on")
	healthcheck := flag.Bool("healthcheck", false, "check that the server on -addr responds, then exit")
	flag.Parse()
	if *healthcheck {
		if err := checkHealth(*addr); err != nil {
			log.Fatal(err)
		}
		return
	}
	// scratch has no /etc/mime.types.
	for ext, typ := range map[string]string{".ogg": "audio/ogg", ".mp3": "audio/mpeg"} {
		if err := mime.AddExtensionType(ext, typ); err != nil {
			log.Fatal(err)
		}
	}
	srv := &http.Server{
		Addr:              *addr,
		Handler:           gzhttp.GzipHandler(newSite()),
		ReadHeaderTimeout: 10 * time.Second,
		WriteTimeout:      time.Minute,
		IdleTimeout:       2 * time.Minute,
	}
	log.Fatal(srv.ListenAndServe())
}

// checkHealth asks the server listening on addr for a file. The image has no shell or wget, so Docker's
// HEALTHCHECK runs this.
func checkHealth(addr string) error {
	host, port, err := net.SplitHostPort(addr)
	if err != nil {
		return err
	}
	if host == "" {
		host = "localhost"
	}
	url := "http://" + net.JoinHostPort(host, port) + "/img/pin-material.svg"
	client := http.Client{Timeout: 5 * time.Second}
	res, err := client.Head(url)
	if err != nil {
		return err
	}
	res.Body.Close()
	if res.StatusCode != http.StatusOK {
		return fmt.Errorf("HEAD %s: %s", url, res.Status)
	}
	return nil
}

// site serves pages rendered at startup.
type site struct {
	front, cats, eduroam []byte
	// modTime is the startup time; embedded files have none.
	modTime time.Time
}

func newSite() *site {
	sections := redirect.Sections()
	return &site{
		front:   mustRender("start.html", newFrontPage(sections, false)),
		cats:    mustRender("start.html", newFrontPage(sections, true)),
		eduroam: mustRender("eduroam.html", nil),
		modTime: time.Now(),
	}
}

// funcs are the template functions. section shows the Special section as General.
var funcs = template.FuncMap{
	"asset": asset,
	"section": func(name string) string {
		if name == "Special" {
			return "General"
		}
		return name
	},
}

// asset returns the URL of a file in public with a hash of its content, such as /css/site.css?v=1a2b3c4d.
// Each change to the file changes its URL, so browsers never pair a new page with an old script or stylesheet.
func asset(p string) string {
	b, err := fs.ReadFile(public, strings.TrimPrefix(p, "/"))
	if err != nil {
		panic(err)
	}
	return fmt.Sprintf("%s?v=%x", p, sha256.Sum256(b))[:len(p)+len("?v=")+8]
}

func mustRender(page string, data any) []byte {
	t := template.Must(template.New(page).Funcs(funcs).ParseFS(templates, "tpl/layout.html", "tpl/icons.html", "tpl/"+page))
	var b bytes.Buffer
	if err := t.ExecuteTemplate(&b, "layout.html", data); err != nil {
		panic(err)
	}
	return b.Bytes()
}

// ServeHTTP ports the old .htaccess: files are served on every host, anything else on a subdomain redirects.
func (s *site) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	p := r.URL.Path
	host, _, _ := strings.Cut(strings.ToLower(r.Host), ":")
	apex := host == "tum.sexy" || host == "www.tum.sexy"
	switch {
	case p == "/index.php":
		redirectToPath(w, r, "/")
	case apex && p == "/":
		if q := r.URL.Query(); q.Has("cats") && q.Get("cats") != "0" {
			writePage(w, s.cats)
		} else {
			writePage(w, s.front)
		}
	case apex && p == "/cats":
		writePage(w, s.cats)
	case p == "/eduroam.php":
		redirectToPath(w, r, "/eduroam")
	case p == "/eduroam":
		writePage(w, s.eduroam)
	case isFile(p):
		s.serveFile(w, r, p)
	case !apex:
		redirect.Serve(w, r)
	case isDir(p):
		http.Redirect(w, r, p+"/", http.StatusMovedPermanently)
	case strings.HasSuffix(p, "/") && isFile(p+"index.html"):
		s.serveFile(w, r, p+"index.html")
	default:
		http.NotFound(w, r)
	}
}

func redirectToPath(w http.ResponseWriter, r *http.Request, path string) {
	target := *r.URL
	target.Path = path
	target.RawPath = ""
	w.Header().Set("Location", target.RequestURI())
	w.WriteHeader(http.StatusMovedPermanently)
}

func writePage(w http.ResponseWriter, page []byte) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Write(page)
}

func isFile(p string) bool {
	info, err := fs.Stat(public, strings.TrimPrefix(p, "/"))
	return err == nil && !info.IsDir()
}

func isDir(p string) bool {
	info, err := fs.Stat(public, strings.TrimPrefix(p, "/"))
	return err == nil && info.IsDir()
}

// serveFile serves p from public. Unlike http.FileServer, it doesn't redirect /pret/index.html or list directories.
func (s *site) serveFile(w http.ResponseWriter, r *http.Request, p string) {
	f, err := public.Open(strings.TrimPrefix(p, "/"))
	if err != nil {
		http.NotFound(w, r)
		return
	}
	defer f.Close()
	// Files change with every deploy but keep their names, so browsers must check before reusing a copy.
	w.Header().Set("Cache-Control", "no-cache")
	http.ServeContent(w, r, p, s.modTime, f.(io.ReadSeeker)) // embed.FS files are seekable
}
