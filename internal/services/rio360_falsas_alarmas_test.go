package services_test

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"sort"
	"sync"
	"testing"
	"time"

	"github.com/stjudewashere/seonaut/internal/config"
	"github.com/stjudewashere/seonaut/internal/issues/errors"
	pagereporters "github.com/stjudewashere/seonaut/internal/issues/page"
	"github.com/stjudewashere/seonaut/internal/models"
	"github.com/stjudewashere/seonaut/internal/services"
)

// Río360: end to end crawl of a fake site that uses a fake third party font host,
// like grispoabogados.com uses Google Fonts. It checks that the false alarms are gone
// and that the real problems planted in the site are still reported.

type e2eRecorder struct {
	mu         sync.Mutex
	nextId     int64
	urls       map[int64]string
	issues     map[int][]string
	done       chan struct{}
	crawl      *models.Crawl
	linkStatus map[string]int
}

func newE2ERecorder() *e2eRecorder {
	return &e2eRecorder{urls: map[int64]string{}, linkStatus: map[string]int{}, issues: map[int][]string{}, done: make(chan struct{})}
}

func (r *e2eRecorder) SavePageReport(pr *models.PageReport, crawlId int64) (*models.PageReport, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.nextId++
	pr.Id = r.nextId
	r.urls[pr.Id] = pr.URL
	for _, l := range pr.ExternalLinks {
		r.linkStatus[l.URL] = l.StatusCode
	}
	return pr, nil
}

func (r *e2eRecorder) SaveIssues(issues <-chan *models.Issue) {
	for i := range issues {
		r.mu.Lock()
		r.issues[i.ErrorType] = append(r.issues[i.ErrorType], r.urls[i.PageReportId])
		r.mu.Unlock()
	}
}

func (r *e2eRecorder) SaveCrawl(p models.Project) (*models.Crawl, error) {
	return &models.Crawl{Id: 1, ProjectId: p.Id, URL: p.URL}, nil
}
func (r *e2eRecorder) GetLastCrawl(p *models.Project) models.Crawl { return models.Crawl{} }
func (r *e2eRecorder) GetLastCrawls(p models.Project, limit int) []models.Crawl {
	return nil
}
func (r *e2eRecorder) DeleteCrawlData(c *models.Crawl)                {}
func (r *e2eRecorder) CountIssuesByPriority(crawlId int64, p int) int { return 0 }
func (r *e2eRecorder) UpdateCrawl(c *models.Crawl) {
	r.crawl = c
	close(r.done)
}

func (r *e2eRecorder) get(errorType int) []string {
	r.mu.Lock()
	defer r.mu.Unlock()
	u := append([]string{}, r.issues[errorType]...)
	sort.Strings(u)
	return u
}

func newFontsServer() *httptest.Server {
	mux := http.NewServeMux()
	mux.HandleFunc("/css2", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/css; charset=utf-8")
		fmt.Fprint(w, "@font-face{font-family:Inter;src:url(/s/inter/v21/UcCO3FwrK3iLTeHuS_nVMrMxCp50.ttf)}")
	})
	mux.HandleFunc("/s/inter/v21/UcCO3FwrK3iLTeHuS_nVMrMxCp50.ttf", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "font/ttf")
		fmt.Fprint(w, "font")
	})
	return httptest.NewServer(mux)
}

func newSiteServer(fonts string, extraHTML string, external map[string]int) *httptest.Server {
	mux := http.NewServeMux()
	hsts := "max-age=31536000; includeSubDomains"
	head := `<head><title>Sitio de prueba con un título razonable</title>` +
		`<link rel="stylesheet" href="` + fonts + `/css2?family=Inter:wght@400&display=swap">` +
		`<link rel="stylesheet" href="/assets/css/style.css"></head>`

	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/" {
			w.Header().Set("Content-Type", "text/html; charset=utf-8")
			w.WriteHeader(http.StatusNotFound)
			fmt.Fprint(w, "<html><head><title>404</title></head><body>No existe</body></html>")
			return
		}
		w.Header().Set("Strict-Transport-Security", hsts)
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		fmt.Fprint(w, `<html lang="es">`+head+`<body><h1>Inicio</h1>`+
			`<img src="/assets/img/hero.webp" alt="a" width="1" height="1">`+
			`<img src="/assets/img/foto_equipo.webp" alt="b" width="1" height="1">`+
			`<img src="/assets/img/mal-tipo.png" alt="c" width="1" height="1">`+
			`<a href="/sin-hsts">sin hsts</a>`+extraHTML+`</body></html>`)
	})
	mux.HandleFunc("/sin-hsts", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		fmt.Fprint(w, `<html lang="es">`+head+`<body><h1>Sin HSTS</h1><a href="/">inicio</a></body></html>`)
	})
	mux.HandleFunc("/assets/css/style.css", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/css")
		fmt.Fprint(w, "body{color:#000}")
	})
	mux.HandleFunc("/assets/img/hero.webp", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "image/webp")
		fmt.Fprint(w, "img")
	})
	mux.HandleFunc("/assets/img/foto_equipo.webp", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "image/webp")
		fmt.Fprint(w, "img")
	})
	mux.HandleFunc("/assets/img/mal-tipo.png", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/plain")
		fmt.Fprint(w, "img")
	})
	for path, status := range external {
		status := status
		mux.HandleFunc(path, func(w http.ResponseWriter, r *http.Request) {
			w.WriteHeader(status)
		})
	}
	return httptest.NewServer(mux)
}

// runE2ECrawl crawls the site and returns the recorder with the issues found.
func runE2ECrawl(t *testing.T, siteURL string, checkExternal bool) *e2eRecorder {
	t.Helper()
	rec := newE2ERecorder()
	broker := services.NewPubSubBroker()
	reportManager := services.NewReportManager(rec)
	for _, r := range pagereporters.GetAllReporters() {
		reportManager.AddPageReporter(r)
	}
	handler := services.NewCrawlerHandler(rec, broker, reportManager)
	svc := services.NewCrawlerService(rec, services.CrawlerServicesContainer{
		Broker:         broker,
		ReportManager:  reportManager,
		CrawlerHandler: handler,
		ArchiveService: services.NewArchiveService(""),
		Config:         &config.CrawlerConfig{Agent: "testbot"},
	})

	p := models.Project{Id: 1, URL: siteURL, CheckExternalLinks: checkExternal}
	if err := svc.StartCrawler(p, models.BasicAuth{}); err != nil {
		t.Fatalf("StartCrawler: %v", err)
	}

	select {
	case <-rec.done:
	case <-time.After(60 * time.Second):
		t.Fatal("crawl did not finish")
	}

	return rec
}

func assertIssues(t *testing.T, rec *e2eRecorder, name string, errorType int, want []string) {
	t.Helper()
	sort.Strings(want)
	got := rec.get(errorType)
	if fmt.Sprint(got) != fmt.Sprint(want) {
		t.Errorf("%s:\n got  %v\n want %v", name, got, want)
	}
}

func TestRio360FalsasAlarmasCrawl(t *testing.T) {
	fonts := newFontsServer()
	defer fonts.Close()
	site := newSiteServer(fonts.URL, "", nil)
	defer site.Close()

	rec := runE2ECrawl(t, site.URL, false)

	// HSTS: only the HTML page without the header. Not the site's static files,
	// not the third party CSS or fonts.
	assertIssues(t, rec, "HSTS", errors.ErrorMissingHSTSHeader, []string{site.URL + "/sin-hsts"})

	// Underscore: the site's own image is reported, the font file with "_" is not.
	assertIssues(t, rec, "Underscore", errors.ErrorUnderscoreURL, []string{site.URL + "/assets/img/foto_equipo.webp"})

	// Media type: the extensionless css2 stylesheet is fine, the png served as
	// text/plain is still reported.
	assertIssues(t, rec, "Media type", errors.ErrorIncorrectMediaType, []string{site.URL + "/assets/img/mal-tipo.png"})
}

// External follow links are information, not a problem: no issue is created but the
// crawl still counts them for the dashboard.
func TestRio360EnlacesFollowComoInformacion(t *testing.T) {
	fonts := newFontsServer()
	defer fonts.Close()
	site := newSiteServer(fonts.URL, `<a href="https://example.org/">externo follow</a>`, nil)
	defer site.Close()

	rec := runE2ECrawl(t, site.URL, false)

	assertIssues(t, rec, "External follow", errors.ErrorExternalWithoutNoFollow, nil)
	if rec.crawl.ExternalFollowLinks != 1 {
		t.Errorf("ExternalFollowLinks = %d, want 1 (shown as information in the dashboard)", rec.crawl.ExternalFollowLinks)
	}
}

// A fake LinkedIn: rejects HEAD with 405 and answers 999 to GET, like the real one
// does with robots. A real broken link (404) must still be reported.
func TestRio360LinkedIn999NoEsEnlaceRoto(t *testing.T) {
	linkedin := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch {
		case r.URL.Path == "/roto":
			w.WriteHeader(http.StatusNotFound)
		case r.Method == http.MethodHead:
			w.WriteHeader(http.StatusMethodNotAllowed)
		default:
			w.WriteHeader(999)
		}
	}))
	defer linkedin.Close()

	fonts := newFontsServer()
	defer fonts.Close()

	perfil := linkedin.URL + "/in/jorge-daniel-grispo/"
	roto := linkedin.URL + "/roto"

	site := newSiteServer(fonts.URL, `<a href="`+perfil+`">LinkedIn</a>`, nil)
	rec := runE2ECrawl(t, site.URL, true)
	site.Close()

	assertIssues(t, rec, "LinkedIn", errors.ErrorExternalLinkBroken, nil)
	if got := rec.linkStatus[perfil]; got != 999 {
		t.Errorf("LinkedIn status = %d, want 999 (checked with GET after HEAD 405)", got)
	}

	site = newSiteServer(fonts.URL, `<a href="`+perfil+`">LinkedIn</a><a href="`+roto+`">roto</a>`, nil)
	defer site.Close()
	rec = runE2ECrawl(t, site.URL, true)

	assertIssues(t, rec, "Real 404", errors.ErrorExternalLinkBroken, []string{site.URL + "/"})
}

// A missing image answered with an HTML error page is reported once, as a 4xx error.
// The page checks (short title, missing lang, security headers...) must not repeat it.
// The site's real pages keep their page checks.
func TestRio360URLConErrorSoloAvisoDeEstado(t *testing.T) {
	fonts := newFontsServer()
	defer fonts.Close()
	site := newSiteServer(fonts.URL, `<img src="/assets/img/no-existe.png" alt="x" width="1" height="1">`,
		map[string]int{})
	defer site.Close()

	rec := runE2ECrawl(t, site.URL, false)
	missing := site.URL + "/assets/img/no-existe.png"

	assertIssues(t, rec, "404", errors.Error40x, []string{missing})
	for _, errorType := range []int{errors.ErrorShortTitle, errors.ErrorNoLang, errors.ErrorMissingHSTSHeader,
		errors.ErrorMissingCSP, errors.ErrorContentTypeOptions, errors.ErrorIncorrectMediaType, errors.ErrorNoH1} {
		for _, u := range rec.get(errorType) {
			if u == missing {
				t.Errorf("issue type %d should not be reported on the 404 URL", errorType)
			}
		}
	}

	// The page without HSTS is still reported.
	assertIssues(t, rec, "HSTS", errors.ErrorMissingHSTSHeader, []string{site.URL + "/sin-hsts"})
}

// A third party site with bot protection (hilton.com answers 403) is a blocked
// verification, not a broken link. A real 404 on the same site is still reported.
func TestRio360Hilton403NoEsEnlaceRoto(t *testing.T) {
	hilton := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/roto" {
			w.WriteHeader(http.StatusNotFound)
			return
		}
		w.WriteHeader(http.StatusForbidden)
	}))
	defer hilton.Close()

	fonts := newFontsServer()
	defer fonts.Close()

	site := newSiteServer(fonts.URL, `<a href="`+hilton.URL+`/en/hilton-honors/">Hilton Honors</a>`, nil)
	rec := runE2ECrawl(t, site.URL, true)
	site.Close()
	assertIssues(t, rec, "Hilton 403", errors.ErrorExternalLinkBroken, nil)

	site = newSiteServer(fonts.URL, `<a href="`+hilton.URL+`/en/hilton-honors/">Hilton Honors</a>`+
		`<a href="`+hilton.URL+`/roto">roto</a>`, nil)
	defer site.Close()
	rec = runE2ECrawl(t, site.URL, true)
	assertIssues(t, rec, "Real 404", errors.ErrorExternalLinkBroken, []string{site.URL + "/"})
}
