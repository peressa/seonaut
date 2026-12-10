package routes

import (
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/stjudewashere/seonaut/internal/models"
	"github.com/stjudewashere/seonaut/internal/services"
)

const testAPIKey = "clave-de-prueba"

var (
	testStart = time.Date(2026, 12, 4, 22, 51, 0, 0, time.UTC)
	testEnd   = time.Date(2026, 12, 4, 22, 58, 30, 0, time.UTC)
)

// Fixed team user repository for CookieSession (noauth).
type fakeUserRepo struct{}

func (fakeUserRepo) FindUserByEmail(email string) (*models.User, error) {
	return &models.User{Id: 2, Email: email, Lang: "es"}, nil
}

type fakeProjectViews struct {
	views map[int]models.ProjectView
}

func (f *fakeProjectViews) GetProjectViews(uid int) []models.ProjectView {
	var v []models.ProjectView
	for id := 1; id <= len(f.views); id++ {
		v = append(v, f.views[id])
	}
	return v
}

func (f *fakeProjectViews) GetProjectView(id, uid int) (*models.ProjectView, error) {
	pv, ok := f.views[id]
	if !ok || uid != 2 {
		return nil, errors.New("not found")
	}
	return &pv, nil
}

type fakeIssues struct{}

func (fakeIssues) GetIssuesCount(cid int64) *models.IssueCount {
	return &models.IssueCount{
		CriticalIssues: []models.IssueGroup{{ErrorType: "ERROR_EMPTY_TITLE", Priority: services.Critical, Count: 12}},
		AlertIssues:    []models.IssueGroup{{ErrorType: "ERROR_SHORT_TITLE", Priority: services.Alert, Count: 3}},
		WarningIssues:  []models.IssueGroup{{ErrorType: "NO_TRANSLATION_FOR_THIS", Priority: services.Warning, Count: 1}},
		PassedIssues:   []models.IssueGroup{{ErrorType: "ERROR_DUPLICATED_TITLE", Priority: services.Alert}},
	}
}

func (fakeIssues) GetPaginatedReportsByIssue(cid int64, page int, eid string) (models.PaginatorView, error) {
	var prs []models.PageReport
	n := 25
	if eid == "NO_TRANSLATION_FOR_THIS" {
		n = 1
	}
	for i := 0; i < n; i++ {
		prs = append(prs, models.PageReport{URL: "https://rio360.com.ar/p" + string(rune('a'+i))})
	}
	return models.PaginatorView{PageReports: prs}, nil
}

type fakeCrawler struct {
	started []int64
	err     error
}

func (f *fakeCrawler) StartCrawler(p models.Project, b models.BasicAuth) error {
	if f.err != nil {
		return f.err
	}
	f.started = append(f.started, p.Id)
	return nil
}

// fakeSaver adds the project to the views, as the real repository would.
type fakeSaver struct {
	views *fakeProjectViews
	saved []models.Project
}

func (f *fakeSaver) SaveProject(p *models.Project, uid int) error {
	p.Id = int64(len(f.views.views) + 1)
	f.saved = append(f.saved, *p)
	f.views.views[int(p.Id)] = models.ProjectView{Project: *p, Crawl: models.Crawl{Crawling: true}}
	return nil
}

type fakeTranslator struct{}

func (fakeTranslator) Trans(lang, s string, args ...interface{}) string {
	es := map[string]string{
		"ERROR_EMPTY_TITLE":      "Páginas sin título",
		"ERROR_EMPTY_TITLE_DESC": "Los títulos ayudan a los buscadores.",
		"ERROR_SHORT_TITLE":      "Títulos demasiado cortos",
	}
	if lang == "es" {
		if t, ok := es[s]; ok {
			return t
		}
	}
	return s
}

type apiFixture struct {
	mux     *http.ServeMux
	crawler *fakeCrawler
	saver   *fakeSaver
}

func newAPIFixture(t *testing.T, key string) *apiFixture {
	t.Helper()
	t.Setenv("SEONAUT_FIXED_USER_EMAIL", "equipo@rio360.com.ar")

	cs := services.NewCookieSession(fakeUserRepo{})
	crawler := &fakeCrawler{}
	views := &fakeProjectViews{views: map[int]models.ProjectView{
			// Finished crawl.
			1: {
				Project: models.Project{Id: 1, URL: "https://rio360.com.ar"},
				Crawl: models.Crawl{Id: 10, Start: testStart, End: testEnd, IssuesEnd: testEnd,
					TotalURLs: 84, CriticalIssues: 12, AlertIssues: 3, WarningIssues: 1},
			},
			// Crawl running.
			2: {
				Project: models.Project{Id: 2, URL: "https://hiltonmendoza.com"},
				Crawl:   models.Crawl{Id: 11, Start: testStart, Crawling: true, TotalURLs: 7},
			},
			// Never crawled: GetLastCrawl returns Id 0 and Crawling true.
			3: {
				Project: models.Project{Id: 3, URL: "https://casinocondor.com"},
				Crawl:   models.Crawl{Crawling: true},
			},
			// BasicAuth project.
			4: {
				Project: models.Project{Id: 4, URL: "https://privado.example", BasicAuth: true},
				Crawl:   models.Crawl{Id: 12, Start: testStart, End: testEnd, IssuesEnd: testEnd},
			},
		}}
	saver := &fakeSaver{views: views}
	h := &apiHandler{
		key:          key,
		auth:         cs.Auth,
		user:         cs.GetUser,
		projectViews: views,
		issues:       fakeIssues{},
		crawler:      crawler,
		translator:   fakeTranslator{},
		projects:     saver,
		agent:        "SEOnautBot/1.0",
	}

	mux := http.NewServeMux()
	// The real app serves its HTML home on "GET /": the API must coexist with it.
	mux.HandleFunc("GET /", func(w http.ResponseWriter, r *http.Request) { w.Write([]byte("<html>app</html>")) })
	registerAPIRoutes(mux, h)

	return &apiFixture{mux: mux, crawler: crawler, saver: saver}
}

func (f *apiFixture) do(method, path, auth string) *httptest.ResponseRecorder {
	return f.send(method, path, auth, "")
}

func (f *apiFixture) send(method, path, auth, body string) *httptest.ResponseRecorder {
	req := httptest.NewRequest(method, path, strings.NewReader(body))
	if auth != "" {
		req.Header.Set("Authorization", auth)
	}
	rec := httptest.NewRecorder()
	f.mux.ServeHTTP(rec, req)
	return rec
}

func decode(t *testing.T, rec *httptest.ResponseRecorder, v interface{}) {
	t.Helper()
	if ct := rec.Header().Get("Content-Type"); !strings.HasPrefix(ct, "application/json") {
		t.Fatalf("Content-Type = %q, want application/json", ct)
	}
	if err := json.Unmarshal(rec.Body.Bytes(), v); err != nil {
		t.Fatalf("invalid json %q: %v", rec.Body.String(), err)
	}
}

func TestAPIDisabledWithoutKey(t *testing.T) {
	f := newAPIFixture(t, "")
	for _, c := range []struct{ method, path string }{
		{"GET", "/api/v1/projects"},
		{"GET", "/api/v1/projects/1/issues"},
		{"GET", "/api/v1/projects/1/crawl"},
		{"POST", "/api/v1/projects/1/crawl"},
		{"GET", "/api/v1/otra"},
	} {
		rec := f.do(c.method, c.path, "Bearer "+testAPIKey)
		if rec.Code != http.StatusNotFound {
			t.Errorf("%s %s = %d, want 404", c.method, c.path, rec.Code)
		}
	}
	if len(f.crawler.started) != 0 {
		t.Errorf("crawler started with the API off")
	}
}

func TestAPIAuth(t *testing.T) {
	f := newAPIFixture(t, testAPIKey)
	for _, auth := range []string{"", "Bearer", "Bearer otra-clave", "Basic " + testAPIKey, testAPIKey} {
		rec := f.do("GET", "/api/v1/projects", auth)
		if rec.Code != http.StatusUnauthorized {
			t.Errorf("auth %q = %d, want 401", auth, rec.Code)
			continue
		}
		var e apiError
		decode(t, rec, &e)
		if e.Error != "no_autorizado" {
			t.Errorf("error = %q", e.Error)
		}
		if rec.Header().Get("WWW-Authenticate") == "" {
			t.Errorf("missing WWW-Authenticate")
		}
	}

	rec := f.do("POST", "/api/v1/projects/1/crawl", "Bearer mala")
	if rec.Code != http.StatusUnauthorized || len(f.crawler.started) != 0 {
		t.Errorf("POST with a wrong key = %d, crawls %v", rec.Code, f.crawler.started)
	}

	if rec := f.do("GET", "/api/v1/projects", "Bearer "+testAPIKey); rec.Code != http.StatusOK {
		t.Errorf("good key = %d, want 200", rec.Code)
	}
}

func TestAPIProjects(t *testing.T) {
	f := newAPIFixture(t, testAPIKey)
	rec := f.do("GET", "/api/v1/projects", "Bearer "+testAPIKey)
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d", rec.Code)
	}

	// Check the raw JSON keys, which is what Traso reads.
	var raw struct {
		Proyectos []map[string]interface{} `json:"proyectos"`
	}
	decode(t, rec, &raw)
	if len(raw.Proyectos) != 4 {
		t.Fatalf("got %d projects, want 4", len(raw.Proyectos))
	}
	for _, k := range []string{"id", "url", "estado", "ultimo_rastreo", "paginas_rastreadas", "problemas"} {
		if _, ok := raw.Proyectos[0][k]; !ok {
			t.Errorf("project missing key %q", k)
		}
	}
	prob := raw.Proyectos[0]["problemas"].(map[string]interface{})
	for _, k := range []string{"criticos", "altos", "medios", "bajos", "total"} {
		if _, ok := prob[k]; !ok {
			t.Errorf("problemas missing key %q", k)
		}
	}

	var got struct {
		Proyectos []apiProject `json:"proyectos"`
	}
	decode(t, rec, &got)

	p := got.Proyectos[0]
	if p.ID != 1 || p.URL != "https://rio360.com.ar" || p.Estado != "terminado" || p.PaginasRastreadas != 84 {
		t.Errorf("project 1 = %+v", p)
	}
	if p.UltimoRastreo == nil || !p.UltimoRastreo.Equal(testEnd) {
		t.Errorf("ultimo_rastreo = %v, want %v", p.UltimoRastreo, testEnd)
	}
	want := apiIssueTotals{Criticos: 12, Altos: 3, Medios: 1, Bajos: 0, Total: 16}
	if p.Problemas != want {
		t.Errorf("problemas = %+v, want %+v", p.Problemas, want)
	}

	if p := got.Proyectos[1]; p.Estado != "en_curso" || p.UltimoRastreo != nil || p.Problemas.Total != 0 {
		t.Errorf("running project = %+v", p)
	}
	if p := got.Proyectos[2]; p.Estado != "sin_rastreos" || p.UltimoRastreo != nil || p.PaginasRastreadas != 0 {
		t.Errorf("never crawled project = %+v", p)
	}
	if !strings.Contains(rec.Body.String(), `"ultimo_rastreo":null`) {
		t.Errorf("missing dates must be null: %s", rec.Body.String())
	}
}

func TestAPIIssues(t *testing.T) {
	f := newAPIFixture(t, testAPIKey)
	rec := f.do("GET", "/api/v1/projects/1/issues", "Bearer "+testAPIKey)
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d: %s", rec.Code, rec.Body.String())
	}

	var got apiIssuesResponse
	decode(t, rec, &got)
	if got.ProyectoID != 1 || got.Estado != "terminado" || got.RastreoID == nil || *got.RastreoID != 10 {
		t.Errorf("header = %+v", got)
	}
	if got.Problemas.Total != 16 {
		t.Errorf("problemas = %+v", got.Problemas)
	}
	if len(got.Tipos) != 3 {
		t.Fatalf("got %d tipos, want 3 (passed checks excluded)", len(got.Tipos))
	}

	c := got.Tipos[0]
	if c.Codigo != "ERROR_EMPTY_TITLE" || c.Nombre != "Páginas sin título" || c.Gravedad != "critico" || c.Cantidad != 12 {
		t.Errorf("critical type = %+v", c)
	}
	if c.Descripcion == "" {
		t.Errorf("missing descripcion")
	}
	if len(c.Ejemplos) != 10 {
		t.Errorf("ejemplos = %d, want 10", len(c.Ejemplos))
	}

	if a := got.Tipos[1]; a.Gravedad != "alto" || a.Nombre != "Títulos demasiado cortos" || a.Descripcion != "" {
		t.Errorf("alert type = %+v", a)
	}
	// Without a translation the code is used as the name.
	if w := got.Tipos[2]; w.Gravedad != "medio" || w.Nombre != "NO_TRANSLATION_FOR_THIS" || len(w.Ejemplos) != 1 {
		t.Errorf("warning type = %+v", w)
	}

	// Running or never crawled: empty list, never null.
	for _, path := range []string{"/api/v1/projects/2/issues", "/api/v1/projects/3/issues"} {
		rec := f.do("GET", path, "Bearer "+testAPIKey)
		if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), `"tipos":[]`) {
			t.Errorf("%s = %d %s", path, rec.Code, rec.Body.String())
		}
	}
}

func TestAPIProjectNotFound(t *testing.T) {
	f := newAPIFixture(t, testAPIKey)
	for _, path := range []string{"/api/v1/projects/99/issues", "/api/v1/projects/abc/crawl", "/api/v1/projects/0/crawl", "/api/v1/nada"} {
		rec := f.do("GET", path, "Bearer "+testAPIKey)
		if rec.Code != http.StatusNotFound {
			t.Errorf("%s = %d, want 404", path, rec.Code)
			continue
		}
		var e apiError
		decode(t, rec, &e)
		if e.Error == "" {
			t.Errorf("%s: empty error code", path)
		}
	}
}

func TestAPICrawlStatus(t *testing.T) {
	f := newAPIFixture(t, testAPIKey)
	cases := map[string]string{
		"/api/v1/projects/1/crawl": "terminado",
		"/api/v1/projects/2/crawl": "en_curso",
		"/api/v1/projects/3/crawl": "sin_rastreos",
	}
	for path, estado := range cases {
		rec := f.do("GET", path, "Bearer "+testAPIKey)
		var got apiCrawlStatus
		decode(t, rec, &got)
		if rec.Code != http.StatusOK || got.Estado != estado {
			t.Errorf("%s = %d %+v, want %s", path, rec.Code, got, estado)
		}
	}

	rec := f.do("GET", "/api/v1/projects/1/crawl", "Bearer "+testAPIKey)
	var raw map[string]interface{}
	decode(t, rec, &raw)
	for _, k := range []string{"proyecto_id", "estado", "rastreo_id", "inicio", "fin", "paginas_rastreadas"} {
		if _, ok := raw[k]; !ok {
			t.Errorf("crawl status missing key %q", k)
		}
	}
	if raw["fin"] != testEnd.Format(time.RFC3339) {
		t.Errorf("fin = %v", raw["fin"])
	}
}

func TestAPICrawlStart(t *testing.T) {
	f := newAPIFixture(t, testAPIKey)

	rec := f.do("POST", "/api/v1/projects/1/crawl", "Bearer "+testAPIKey)
	if rec.Code != http.StatusAccepted {
		t.Fatalf("start = %d: %s", rec.Code, rec.Body.String())
	}
	var got apiCrawlStatus
	decode(t, rec, &got)
	if got.ProyectoID != 1 || got.Estado != "en_curso" {
		t.Errorf("start response = %+v", got)
	}
	if len(f.crawler.started) != 1 || f.crawler.started[0] != 1 {
		t.Errorf("started = %v", f.crawler.started)
	}

	// Already running.
	if rec := f.do("POST", "/api/v1/projects/2/crawl", "Bearer "+testAPIKey); rec.Code != http.StatusConflict {
		t.Errorf("running project = %d, want 409", rec.Code)
	}
	// BasicAuth projects need the form in the app.
	if rec := f.do("POST", "/api/v1/projects/4/crawl", "Bearer "+testAPIKey); rec.Code != http.StatusUnprocessableEntity {
		t.Errorf("basic auth project = %d, want 422", rec.Code)
	}
	// Unknown project.
	if rec := f.do("POST", "/api/v1/projects/99/crawl", "Bearer "+testAPIKey); rec.Code != http.StatusNotFound {
		t.Errorf("unknown project = %d, want 404", rec.Code)
	}
	// The crawler refuses (for example, a crawl started by someone else meanwhile).
	f.crawler.err = errors.New("project is already being crawled")
	if rec := f.do("POST", "/api/v1/projects/3/crawl", "Bearer "+testAPIKey); rec.Code != http.StatusConflict {
		t.Errorf("crawler error = %d, want 409", rec.Code)
	}
	if len(f.crawler.started) != 1 {
		t.Errorf("unexpected crawls: %v", f.crawler.started)
	}
}

func TestAPIDoesNotShadowApp(t *testing.T) {
	f := newAPIFixture(t, testAPIKey)
	rec := f.do("GET", "/", "")
	if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), "<html>") {
		t.Errorf("GET / = %d %q", rec.Code, rec.Body.String())
	}
}

func TestAPIProjectAdd(t *testing.T) {
	f := newAPIFixture(t, testAPIKey)

	rec := f.send("POST", "/api/v1/projects", "Bearer "+testAPIKey, `{"url":"https://www.nuevo.com.ar/contacto"}`)
	if rec.Code != http.StatusCreated {
		t.Fatalf("status = %d: %s", rec.Code, rec.Body.String())
	}
	var p apiProject
	decode(t, rec, &p)
	if p.ID != 5 || p.URL != "https://www.nuevo.com.ar" || p.Estado != crawlNone {
		t.Errorf("project = %+v", p)
	}
	saved := f.saver.saved[0]
	if !saved.CrawlSitemap || saved.UserAgent != "SEOnautBot/1.0" {
		t.Errorf("saved = %+v", saved)
	}
	if len(f.crawler.started) != 1 || f.crawler.started[0] != 5 {
		t.Errorf("crawls = %v, want the new project's first crawl", f.crawler.started)
	}

	// The same site again, with or without www: the existing one, not a copy.
	for _, u := range []string{"https://nuevo.com.ar", "https://rio360.com.ar/"} {
		rec = f.send("POST", "/api/v1/projects", "Bearer "+testAPIKey, `{"url":"`+u+`"}`)
		if rec.Code != http.StatusOK {
			t.Errorf("%s again = %d", u, rec.Code)
		}
	}
	if len(f.saver.saved) != 1 {
		t.Errorf("saved %d projects, want 1", len(f.saver.saved))
	}

	for _, body := range []string{"", "{}", `{"url":"ftp://x.com"}`, `{"url":"nuevo.com.ar"}`} {
		if rec := f.send("POST", "/api/v1/projects", "Bearer "+testAPIKey, body); rec.Code != http.StatusBadRequest {
			t.Errorf("body %q = %d, want 400", body, rec.Code)
		}
	}
	if rec := f.send("POST", "/api/v1/projects", "Bearer mala", `{"url":"https://otro.com"}`); rec.Code != http.StatusUnauthorized {
		t.Errorf("wrong key = %d", rec.Code)
	}
}
