// Package web serves a local page where you enter a competition id, preview
// its check-in PDFs and download them through the browser.
package web

import (
	"bytes"
	"embed"
	"fmt"
	"html/template"
	"log"
	"mime"
	"net"
	"net/http"
	"os/exec"
	"runtime"
	"strings"
	"sync"
	"time"

	"cubing-check-in-sheets/generater"
)

//go:embed index.html
var indexHTML string

var page = template.Must(template.New("index").Parse(indexHTML))

// assets holds the style sheet, scripts and icons, shared with the GitHub
// Pages site (see site/build.sh).
//
//go:embed assets
var assets embed.FS

// cacheTTL is how long a fetched competition is reused for previews and
// downloads. Submitting the form always fetches it again.
const cacheTTL = 10 * time.Minute

type cached struct {
	res *generater.Result
	at  time.Time
}

// Generator builds the check-in files of a competition (generater.Gen).
type Generator interface {
	Generate(id string) (*generater.Result, error)
}

type server struct {
	gen   Generator
	mu    sync.Mutex
	cache map[string]cached
}

// Handler returns the web page's HTTP handler.
func Handler(gen Generator) http.Handler {
	s := &server{gen: gen, cache: map[string]cached{}}
	mux := http.NewServeMux()
	mux.HandleFunc("/", s.index)
	mux.HandleFunc("/pdf", s.pdf)
	mux.HandleFunc("/zip", s.zip)
	mux.Handle("/assets/", http.FileServer(http.FS(assets)))
	return mux
}

// Run serves the page on addr (falling back to a free port if addr is taken)
// and, if openBrowser is set, opens it in the default browser.
func Run(gen Generator, addr string, openBrowser bool) error {
	ln, err := net.Listen("tcp", addr)
	if err != nil {
		log.Printf("%s is not available (%v), using a free port", addr, err)
		if ln, err = net.Listen("tcp", "127.0.0.1:0"); err != nil {
			return err
		}
	}
	url := "http://" + ln.Addr().String()
	fmt.Printf("Cubing Check-in Sheets is running at %s\nPress Ctrl+C to stop.\n", url)
	if openBrowser {
		open(url)
	}

	srv := &http.Server{Handler: Handler(gen), ReadHeaderTimeout: 10 * time.Second}
	return srv.Serve(ln)
}

// result returns the competition's files and when they were loaded, from the
// cache unless fresh is set.
func (s *server) result(id string, fresh bool) (cached, error) {
	key := strings.ToLower(id)
	s.mu.Lock()
	c, ok := s.cache[key]
	s.mu.Unlock()
	if ok && !fresh && time.Since(c.at) < cacheTTL {
		return c, nil
	}
	// Not locked: the page loads again by itself, and a slow answer from WCA
	// must not hold up a download meanwhile.
	res, err := s.gen.Generate(id)
	if err != nil {
		return cached{}, err
	}
	c = cached{res: res, at: time.Now()}
	s.mu.Lock()
	s.cache[key] = c
	s.mu.Unlock()
	return c, nil
}

type pageData struct {
	ID      string
	Err     string
	Result  *generater.Result
	Loaded  int64 // when Result was loaded, in Unix milliseconds
	Current generater.File
}

func (s *server) index(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path != "/" {
		http.NotFound(w, r)
		return
	}
	q := r.URL.Query()
	data := pageData{ID: generater.ParseCompetitionID(q.Get("id"))}
	if data.ID != "" {
		c, err := s.result(data.ID, q.Get("refresh") != "")
		if err != nil {
			data.Err = err.Error()
		} else {
			data.Result = c.res
			data.Loaded = c.at.UnixMilli()
			data.ID = c.res.CompetitionID
			data.Current = c.res.PreviewFile(q.Get("file"))
		}
	}

	var buf bytes.Buffer
	if err := page.Execute(&buf, data); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	buf.WriteTo(w)
}

// pdf serves one check-in PDF: inline for the preview, or as an attachment
// (download=1) so the browser saves it with its own download manager.
func (s *server) pdf(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	c, err := s.result(generater.ParseCompetitionID(q.Get("id")), false)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadGateway)
		return
	}
	f, ok := c.res.File(q.Get("file"))
	if !ok {
		http.Error(w, "unknown file", http.StatusNotFound)
		return
	}

	var buf bytes.Buffer
	if err := generater.WritePDF(&buf, f); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	disposition := "inline"
	if q.Get("download") != "" {
		disposition = "attachment"
	}
	send(w, "application/pdf", disposition, f.Name, &buf)
}

// zip serves all check-in PDFs of a competition in one zip file.
func (s *server) zip(w http.ResponseWriter, r *http.Request) {
	c, err := s.result(generater.ParseCompetitionID(r.URL.Query().Get("id")), false)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadGateway)
		return
	}

	var buf bytes.Buffer
	if err := generater.WriteZip(&buf, c.res.Files); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	send(w, "application/zip", "attachment", c.res.ZipName(), &buf)
}

func send(w http.ResponseWriter, contentType, disposition, filename string, body *bytes.Buffer) {
	w.Header().Set("Content-Type", contentType)
	w.Header().Set("Content-Disposition", mime.FormatMediaType(disposition, map[string]string{"filename": filename}))
	w.Header().Set("Cache-Control", "no-store")
	body.WriteTo(w)
}

func open(url string) {
	var cmd *exec.Cmd
	switch runtime.GOOS {
	case "darwin":
		cmd = exec.Command("open", url)
	case "windows":
		cmd = exec.Command("rundll32", "url.dll,FileProtocolHandler", url)
	default:
		cmd = exec.Command("xdg-open", url)
	}
	if err := cmd.Start(); err != nil {
		log.Printf("cannot open the browser (%v): open %s yourself", err, url)
	}
}
