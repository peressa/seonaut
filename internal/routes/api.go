package routes

// Río360 fork: JSON API for Traso.
//
// Read access to projects and issues, adding a site and starting a crawl. It is
// enabled only when SEONAUT_API_KEY is set; every request must send
// "Authorization: Bearer <SEONAUT_API_KEY>". Without the variable every
// /api/v1 route answers 404, as if the API did not exist.
//
// The handlers reuse the existing services (ProjectViewService,
// IssueService, CrawlerService, Translator); there is no SQL here.

import (
	"context"
	"crypto/subtle"
	"encoding/json"
	"log"
	"net/http"
	"net/url"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/stjudewashere/seonaut/internal/models"
	"github.com/stjudewashere/seonaut/internal/services"
)

const (
	apiLang          = "es" // Issue names are returned in Spanish.
	apiMaxSampleURLs = 10   // Example URLs returned per issue type.

	crawlNone     = "sin_rastreos"
	crawlRunning  = "en_curso"
	crawlFinished = "terminado"
)

type (
	apiProjectViews interface {
		GetProjectViews(uid int) []models.ProjectView
		GetProjectView(id, uid int) (*models.ProjectView, error)
	}

	apiIssues interface {
		GetIssuesCount(crawlID int64) *models.IssueCount
		GetPaginatedReportsByIssue(crawlId int64, currentPage int, issueId string) (models.PaginatorView, error)
	}

	apiCrawler interface {
		StartCrawler(p models.Project, b models.BasicAuth) error
	}

	apiProjects interface {
		SaveProject(p *models.Project, userId int) error
	}

	apiTranslator interface {
		Trans(lang, s string, args ...interface{}) string
	}

	apiHandler struct {
		key          string
		auth         func(func(http.ResponseWriter, *http.Request)) http.HandlerFunc
		user         func(context.Context) (*models.User, bool)
		projectViews apiProjectViews
		issues       apiIssues
		crawler      apiCrawler
		translator   apiTranslator
		projects     apiProjects
		agent        string
	}
)

// JSON shapes. Dates are RFC 3339 strings or null.
type (
	apiIssueTotals struct {
		Criticos int `json:"criticos"`
		Altos    int `json:"altos"`
		Medios   int `json:"medios"`
		Bajos    int `json:"bajos"`
		Total    int `json:"total"`
	}

	apiCrawlStatus struct {
		ProyectoID        int64      `json:"proyecto_id"`
		Estado            string     `json:"estado"`
		RastreoID         *int64     `json:"rastreo_id"`
		Inicio            *time.Time `json:"inicio"`
		Fin               *time.Time `json:"fin"`
		PaginasRastreadas int        `json:"paginas_rastreadas"`
	}

	apiProject struct {
		ID                int64          `json:"id"`
		URL               string         `json:"url"`
		Estado            string         `json:"estado"`
		UltimoRastreo     *time.Time     `json:"ultimo_rastreo"`
		PaginasRastreadas int            `json:"paginas_rastreadas"`
		Problemas         apiIssueTotals `json:"problemas"`
	}

	apiIssueType struct {
		Codigo      string   `json:"codigo"`
		Nombre      string   `json:"nombre"`
		Descripcion string   `json:"descripcion"`
		Gravedad    string   `json:"gravedad"`
		Cantidad    int      `json:"cantidad"`
		Ejemplos    []string `json:"ejemplos"`
	}

	apiIssuesResponse struct {
		ProyectoID    int64          `json:"proyecto_id"`
		URL           string         `json:"url"`
		Estado        string         `json:"estado"`
		RastreoID     *int64         `json:"rastreo_id"`
		UltimoRastreo *time.Time     `json:"ultimo_rastreo"`
		Problemas     apiIssueTotals `json:"problemas"`
		Tipos         []apiIssueType `json:"tipos"`
	}

	apiError struct {
		Error   string `json:"error"`
		Mensaje string `json:"mensaje"`
	}
)

// registerAPIRoutes adds the /api/v1 routes to mux.
func registerAPIRoutes(mux *http.ServeMux, h *apiHandler) {
	mux.HandleFunc("GET /api/v1/projects", h.guard(h.projectsHandler))
	mux.HandleFunc("POST /api/v1/projects", h.guard(h.projectAddHandler))
	mux.HandleFunc("GET /api/v1/projects/{id}/issues", h.guard(h.issuesHandler))
	mux.HandleFunc("GET /api/v1/projects/{id}/crawl", h.guard(h.crawlStatusHandler))
	mux.HandleFunc("POST /api/v1/projects/{id}/crawl", h.guard(h.crawlStartHandler))
	// Anything else under /api/ is a JSON 404, never the HTML app.
	notFound := h.guard(func(w http.ResponseWriter, r *http.Request) {
		writeAPIError(w, http.StatusNotFound, "no_encontrado", "Ruta inexistente.")
	})
	mux.HandleFunc("GET /api/", notFound)
	mux.HandleFunc("POST /api/", notFound)
}

// newAPIHandler builds the API handler from the services container.
func newAPIHandler(c *services.Container) *apiHandler {
	return &apiHandler{
		key:          os.Getenv("SEONAUT_API_KEY"),
		auth:         c.CookieSession.Auth,
		user:         c.CookieSession.GetUser,
		projectViews: c.ProjectViewService,
		issues:       c.IssueService,
		crawler:      c.CrawlerService,
		translator:   c.Translator,
		projects:     c.ProjectService,
		agent:        c.Config.Crawler.Agent,
	}
}

// guard answers 404 when the API is off, 401 when the Bearer key is wrong,
// and otherwise runs f as the fixed team user.
func (h *apiHandler) guard(f func(http.ResponseWriter, *http.Request)) http.HandlerFunc {
	withUser := h.auth(f)
	return func(w http.ResponseWriter, r *http.Request) {
		if h.key == "" {
			http.NotFound(w, r)
			return
		}

		auth := r.Header.Get("Authorization")
		token, found := strings.CutPrefix(auth, "Bearer ")
		if !found || subtle.ConstantTimeCompare([]byte(strings.TrimSpace(token)), []byte(h.key)) != 1 {
			w.Header().Set("WWW-Authenticate", `Bearer realm="seonaut"`)
			writeAPIError(w, http.StatusUnauthorized, "no_autorizado", "Falta la clave o no es válida.")
			return
		}

		w.Header().Set("Cache-Control", "no-store")
		withUser(w, r)
	}
}

// GET /api/v1/projects
func (h *apiHandler) projectsHandler(w http.ResponseWriter, r *http.Request) {
	user, ok := h.user(r.Context())
	if !ok {
		writeAPIError(w, http.StatusInternalServerError, "sin_usuario", "No hay usuario del equipo.")
		return
	}

	projects := []apiProject{}
	for _, pv := range h.projectViews.GetProjectViews(user.Id) {
		status := crawlStatus(pv)
		projects = append(projects, apiProject{
			ID:                pv.Project.Id,
			URL:               pv.Project.URL,
			Estado:            status.Estado,
			UltimoRastreo:     status.Fin,
			PaginasRastreadas: status.PaginasRastreadas,
			Problemas:         issueTotals(pv.Crawl, status.Estado),
		})
	}

	writeJSON(w, http.StatusOK, struct {
		Proyectos []apiProject `json:"proyectos"`
	}{projects})
}

// POST /api/v1/projects  {"url": "https://example.com"}
// Adds the site with the same defaults as the form (sitemap on, the
// configured user agent) and starts its first crawl. A site that is already a
// project is not added twice: the answer is the existing one, with 200.
func (h *apiHandler) projectAddHandler(w http.ResponseWriter, r *http.Request) {
	user, ok := h.user(r.Context())
	if !ok {
		writeAPIError(w, http.StatusInternalServerError, "sin_usuario", "No hay usuario del equipo.")
		return
	}

	var body struct {
		URL string `json:"url"`
	}
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 4096)).Decode(&body); err != nil {
		writeAPIError(w, http.StatusBadRequest, "url_invalida", "Mandá {\"url\": \"https://...\"}.")
		return
	}
	u, err := url.Parse(strings.TrimSpace(body.URL))
	if err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Host == "" {
		writeAPIError(w, http.StatusBadRequest, "url_invalida", "La dirección tiene que empezar con https://.")
		return
	}
	site := u.Scheme + "://" + u.Host

	if pv, found := h.findProject(user.Id, u.Host); found {
		writeJSON(w, http.StatusOK, h.project(pv))
		return
	}

	p := &models.Project{URL: site, CrawlSitemap: true, UserAgent: h.agent}
	if err := h.projects.SaveProject(p, user.Id); err != nil {
		writeAPIError(w, http.StatusBadRequest, "no_se_pudo_agregar", "No se pudo agregar: "+err.Error())
		return
	}

	pv, found := h.findProject(user.Id, u.Host)
	if !found {
		writeAPIError(w, http.StatusInternalServerError, "no_se_pudo_agregar", "Se agregó pero no aparece en la lista.")
		return
	}
	if err := h.crawler.StartCrawler(pv.Project, models.BasicAuth{}); err != nil {
		log.Printf("api: first crawl for %s error: %v\n", pv.Project.URL, err)
	}
	writeJSON(w, http.StatusCreated, h.project(pv))
}

// findProject finds the team's project for a host, with or without "www.".
func (h *apiHandler) findProject(uid int, host string) (models.ProjectView, bool) {
	bare := func(s string) string { return strings.TrimPrefix(strings.ToLower(s), "www.") }
	for _, pv := range h.projectViews.GetProjectViews(uid) {
		if u, err := url.Parse(pv.Project.URL); err == nil && bare(u.Host) == bare(host) {
			return pv, true
		}
	}
	return models.ProjectView{}, false
}

func (h *apiHandler) project(pv models.ProjectView) apiProject {
	status := crawlStatus(pv)
	return apiProject{
		ID:                pv.Project.Id,
		URL:               pv.Project.URL,
		Estado:            status.Estado,
		UltimoRastreo:     status.Fin,
		PaginasRastreadas: status.PaginasRastreadas,
		Problemas:         issueTotals(pv.Crawl, status.Estado),
	}
}

// GET /api/v1/projects/{id}/issues
func (h *apiHandler) issuesHandler(w http.ResponseWriter, r *http.Request) {
	pv, ok := h.projectView(w, r)
	if !ok {
		return
	}

	status := crawlStatus(*pv)
	resp := apiIssuesResponse{
		ProyectoID:    pv.Project.Id,
		URL:           pv.Project.URL,
		Estado:        status.Estado,
		RastreoID:     status.RastreoID,
		UltimoRastreo: status.Fin,
		Problemas:     issueTotals(pv.Crawl, status.Estado),
		Tipos:         []apiIssueType{},
	}

	// Only a finished crawl has complete issues.
	if status.Estado == crawlFinished {
		count := h.issues.GetIssuesCount(pv.Crawl.Id)
		for _, groups := range [][]models.IssueGroup{count.CriticalIssues, count.AlertIssues, count.WarningIssues} {
			for _, g := range groups {
				resp.Tipos = append(resp.Tipos, h.issueType(pv.Crawl.Id, g))
			}
		}
	}

	writeJSON(w, http.StatusOK, resp)
}

// GET /api/v1/projects/{id}/crawl
func (h *apiHandler) crawlStatusHandler(w http.ResponseWriter, r *http.Request) {
	pv, ok := h.projectView(w, r)
	if !ok {
		return
	}

	writeJSON(w, http.StatusOK, crawlStatus(*pv))
}

// POST /api/v1/projects/{id}/crawl
// Starts a crawl the same way /crawl/start does.
func (h *apiHandler) crawlStartHandler(w http.ResponseWriter, r *http.Request) {
	pv, ok := h.projectView(w, r)
	if !ok {
		return
	}

	if s := crawlStatus(*pv); s.Estado == crawlRunning {
		writeAPIError(w, http.StatusConflict, "rastreo_en_curso", "Ya hay un rastreo en curso para este proyecto.")
		return
	}

	if pv.Project.BasicAuth {
		writeAPIError(w, http.StatusUnprocessableEntity, "requiere_basic_auth", "El proyecto usa BasicAuth: lanzá el rastreo desde SEOnaut.")
		return
	}

	if err := h.crawler.StartCrawler(pv.Project, models.BasicAuth{}); err != nil {
		log.Printf("api: start crawler for %s error: %v\n", pv.Project.URL, err)
		writeAPIError(w, http.StatusConflict, "no_se_pudo_iniciar", "No se pudo iniciar el rastreo: "+err.Error())
		return
	}

	// Read the status again so the answer reflects the new crawl.
	status := apiCrawlStatus{ProyectoID: pv.Project.Id, Estado: crawlRunning}
	if user, ok := h.user(r.Context()); ok {
		if fresh, err := h.projectViews.GetProjectView(int(pv.Project.Id), user.Id); err == nil {
			if s := crawlStatus(*fresh); s.Estado == crawlRunning {
				status = s
			}
		}
	}

	writeJSON(w, http.StatusAccepted, status)
}

// projectView loads the project in the {id} path value for the team user.
// It writes the error response and returns false when it can't.
func (h *apiHandler) projectView(w http.ResponseWriter, r *http.Request) (*models.ProjectView, bool) {
	user, ok := h.user(r.Context())
	if !ok {
		writeAPIError(w, http.StatusInternalServerError, "sin_usuario", "No hay usuario del equipo.")
		return nil, false
	}

	id, err := strconv.Atoi(r.PathValue("id"))
	if err != nil || id < 1 {
		writeAPIError(w, http.StatusNotFound, "proyecto_no_encontrado", "No existe el proyecto.")
		return nil, false
	}

	pv, err := h.projectViews.GetProjectView(id, user.Id)
	if err != nil {
		writeAPIError(w, http.StatusNotFound, "proyecto_no_encontrado", "No existe el proyecto.")
		return nil, false
	}

	return pv, true
}

// issueType builds one issue type with its Spanish name and up to
// apiMaxSampleURLs example URLs.
func (h *apiHandler) issueType(crawlID int64, g models.IssueGroup) apiIssueType {
	it := apiIssueType{
		Codigo:      g.ErrorType,
		Nombre:      h.trans(g.ErrorType),
		Descripcion: h.trans(g.ErrorType + "_DESC"),
		Gravedad:    severityName(g.Priority),
		Cantidad:    g.Count,
		Ejemplos:    []string{},
	}
	if it.Descripcion == g.ErrorType+"_DESC" {
		it.Descripcion = ""
	}

	pv, err := h.issues.GetPaginatedReportsByIssue(crawlID, 1, g.ErrorType)
	if err != nil {
		return it
	}
	for _, pr := range pv.PageReports {
		if len(it.Ejemplos) == apiMaxSampleURLs {
			break
		}
		it.Ejemplos = append(it.Ejemplos, pr.URL)
	}

	return it
}

func (h *apiHandler) trans(key string) string {
	if h.translator == nil {
		return key
	}
	return h.translator.Trans(apiLang, key)
}

// crawlStatus describes the project's last crawl.
// GetLastCrawl marks a project without crawls as "crawling" with Id 0,
// so that case is told apart here.
func crawlStatus(pv models.ProjectView) apiCrawlStatus {
	s := apiCrawlStatus{ProyectoID: pv.Project.Id, Estado: crawlNone}
	c := pv.Crawl
	if c.Id == 0 {
		return s
	}

	id := c.Id
	s.RastreoID = &id
	s.PaginasRastreadas = c.TotalURLs
	if !c.Start.IsZero() {
		start := c.Start
		s.Inicio = &start
	}

	if c.Crawling {
		s.Estado = crawlRunning
		return s
	}

	s.Estado = crawlFinished
	end := c.IssuesEnd
	if end.IsZero() {
		end = c.End
	}
	if !end.IsZero() {
		s.Fin = &end
	}

	return s
}

// issueTotals counts the last finished crawl's issues by severity.
// SEOnaut has three levels: critical, alert and warning. They map to
// criticos, altos and medios; bajos is always 0 and kept for Traso.
func issueTotals(c models.Crawl, estado string) apiIssueTotals {
	if estado != crawlFinished {
		return apiIssueTotals{}
	}
	t := apiIssueTotals{
		Criticos: c.CriticalIssues,
		Altos:    c.AlertIssues,
		Medios:   c.WarningIssues,
	}
	t.Total = t.Criticos + t.Altos + t.Medios + t.Bajos
	return t
}

func severityName(priority int) string {
	switch priority {
	case services.Critical:
		return "critico"
	case services.Alert:
		return "alto"
	case services.Warning:
		return "medio"
	default:
		return "bajo"
	}
}

func writeJSON(w http.ResponseWriter, status int, v interface{}) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(v); err != nil {
		log.Printf("api: write json: %v", err)
	}
}

func writeAPIError(w http.ResponseWriter, status int, code, msg string) {
	writeJSON(w, status, apiError{Error: code, Mensaje: msg})
}
