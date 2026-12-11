package page_test

import (
	"net/http"
	"net/url"
	"strings"
	"testing"

	"github.com/antchfx/htmlquery"
	"github.com/stjudewashere/seonaut/internal/issues/errors"
	"github.com/stjudewashere/seonaut/internal/issues/page"
	"github.com/stjudewashere/seonaut/internal/models"

	"golang.org/x/net/html"
)

// Test the LittleContent reporter with a pageReport that does not
// have a little content issue. The reporter should not report the issue.
func TestLittelContentNoIssues(t *testing.T) {
	pageReport := &models.PageReport{
		Crawled:    true,
		MediaType:  "text/html",
		StatusCode: 200,
		Words:      300,
	}

	reporter := page.NewLittleContentReporter()
	if reporter.ErrorType != errors.ErrorLittleContent {
		t.Errorf("TestNoIssues: error type is not correct")
	}

	reportsIssue := reporter.Callback(pageReport, &html.Node{}, &http.Header{})

	if reportsIssue == true {
		t.Errorf("TestLittelContentNoIssues: reportsIssue should be false")
	}
}

// Test the LittleContent reporter with a pageReport that does
// have a little content issue. The reporter should report the issue.
func TestLittleContentIssues(t *testing.T) {
	pageReport := &models.PageReport{
		Crawled:    true,
		MediaType:  "text/html",
		StatusCode: 200,
		Words:      30,
	}

	reporter := page.NewLittleContentReporter()
	if reporter.ErrorType != errors.ErrorLittleContent {
		t.Errorf("TestNoIssues: error type is not correct")
	}

	reportsIssue := reporter.Callback(pageReport, &html.Node{}, &http.Header{})

	if reportsIssue == false {
		t.Errorf("TestLittleContentIssues: reportsIssue should be true")
	}
}

// Test NewIncorrectMediaType with URLs that have correct media types.
// It should not report any issue.
func TestIncorrectMediaTypeNoIssues(t *testing.T) {
	u := "https://example.com/no-issues"
	parsedURL, err := url.Parse(u)
	if err != nil {
		t.Errorf("error parsing URL: %v", err)
	}

	pageReport := &models.PageReport{
		MediaType: "text/html",
		URL:       u,
		ParsedURL: parsedURL,
	}

	reporter := page.NewIncorrectMediaTypeReporter()
	if reporter.ErrorType != errors.ErrorIncorrectMediaType {
		t.Errorf("TestNoIssues: error type is not correct")
	}

	reportsIssue := reporter.Callback(pageReport, &html.Node{}, &http.Header{})
	if reportsIssue == true {
		t.Errorf("reportsIssue should be false")
	}

	// Test javascript extension.
	u = "https://example.com/script.js"
	parsedURL, err = url.Parse(u)
	if err != nil {
		t.Errorf("error parsing URL: %v", err)
	}

	pageReport = &models.PageReport{
		MediaType: "application/javascript",
		URL:       u,
		ParsedURL: parsedURL,
	}

	reportsIssue = reporter.Callback(pageReport, &html.Node{}, &http.Header{})
	if reportsIssue == true {
		t.Errorf("reportsIssue should be false")
	}
}

// Test NewIncorrectMediaType with URLs that have incorrect media types.
// It should report the issues.
func TestIncorrectMediaTypeIssues(t *testing.T) {
	pageReport := &models.PageReport{StatusCode: 200} // Test missing media type

	reporter := page.NewIncorrectMediaTypeReporter()
	if reporter.ErrorType != errors.ErrorIncorrectMediaType {
		t.Errorf("TestNoIssues: error type is not correct")
	}

	reportsIssue := reporter.Callback(pageReport, &html.Node{}, &http.Header{})
	if reportsIssue == false {
		t.Errorf("reportsIssue should be true")
	}

	// Test media type that doesn't match the file extension.
	u := "https://example.com/issues.pdf"
	parsedURL, err := url.Parse(u)
	if err != nil {
		t.Errorf("error parsing URL: %v", err)
	}

	pageReport = &models.PageReport{
		MediaType:  "text/html",
		URL:        u,
		ParsedURL:  parsedURL,
		StatusCode: 200,
	}

	reportsIssue = reporter.Callback(pageReport, &html.Node{}, &http.Header{})
	if reportsIssue == false {
		t.Errorf("reportsIssue should be true")
	}
}

func TestDuplicatedIdIssues(t *testing.T) {
	pageReport := &models.PageReport{
		Crawled:    true,
		MediaType:  "text/html",
		StatusCode: 200,
	}

	reporter := page.NewDuplicatedIdReporter()
	if reporter.ErrorType != errors.ErrorDuplicatedId {
		t.Errorf("error type is not correct")
	}

	html := strings.NewReader(`
		<html>
			<body>
				<div id="header">Header 1</div>
				<div id="header2">Header 2</div>
				<span id="header">Header 3</div>
			</body>
		</html>`)

	doc, err := htmlquery.Parse(html)
	if err != nil {
		t.Errorf("error parsing html")
	}

	reportsIssue := reporter.Callback(pageReport, doc, &http.Header{})
	if reportsIssue == false {
		t.Errorf("reportsIssue should be true")
	}
}

func TestDuplicatedIdNoIssues(t *testing.T) {
	pageReport := &models.PageReport{
		Crawled:    true,
		MediaType:  "text/html",
		StatusCode: 200,
	}

	reporter := page.NewDuplicatedIdReporter()
	if reporter.ErrorType != errors.ErrorDuplicatedId {
		t.Errorf("error type is not correct")
	}

	html := strings.NewReader(`
		<html>
			<body>
				<div id="header">Header 1</div>
				<div id="header2">Header 2</div>
				<span id="header3">Header 3</div>
			</body>
		</html>`)

	doc, err := htmlquery.Parse(html)
	if err != nil {
		t.Errorf("error parsing html")
	}

	reportsIssue := reporter.Callback(pageReport, doc, &http.Header{})
	if reportsIssue == true {
		t.Errorf("reportsIssue should be false")
	}
}

// Test the DOMSize reporter with a document with a node count below the specified limit.
// The reporter should not report any issue.
func TestDOMSizeNoIssues(t *testing.T) {
	pageReport := &models.PageReport{
		Crawled:    true,
		MediaType:  "text/html",
		StatusCode: 200,
	}

	reporter := page.NewDOMSizeReporter(1500)
	if reporter.ErrorType != errors.ErrorDOMSize {
		t.Errorf("error type is not correct")
	}

	html := strings.NewReader(`
		<html>
			<body>
				<div>DOM Size Test</div>
			</body>
		</html>`)

	doc, err := htmlquery.Parse(html)
	if err != nil {
		t.Errorf("error parsing html")
	}

	reportsIssue := reporter.Callback(pageReport, doc, &http.Header{})
	if reportsIssue == true {
		t.Errorf("reportsIssue should be false")
	}
}

// Test the DOMSize reporter with a document with a node count higher than the specified size.
// The reporter should report an issue.
func TestDOMSizeIssues(t *testing.T) {
	pageReport := &models.PageReport{
		Crawled:    true,
		MediaType:  "text/html",
		StatusCode: 200,
	}

	reporter := page.NewDOMSizeReporter(3)
	if reporter.ErrorType != errors.ErrorDOMSize {
		t.Errorf("error type is not correct")
	}

	html := strings.NewReader(`
		<html>
			<body>
				<div>DOM Size Test</div>
				<div>DOM Size Test</div>
				<div>DOM Size Test</div>
				<div>DOM Size Test</div>
				<div>DOM Size Test</div>
			</body>
		</html>`)

	doc, err := htmlquery.Parse(html)
	if err != nil {
		t.Errorf("error parsing html")
	}

	reportsIssue := reporter.Callback(pageReport, doc, &http.Header{})
	if reportsIssue == false {
		t.Errorf("reportsIssue should be true")
	}
}

// A stylesheet without extension served as text/css (Google Fonts css2 URLs) must not
// be reported. The same URL served with the wrong type, or a page without extension
// served as text/css when it is not used as a stylesheet, must still be reported.
func TestIncorrectMediaTypeStylesheet(t *testing.T) {
	reporter := page.NewIncorrectMediaTypeReporter()

	u := "https://fonts.googleapis.com/css2?family=Playfair+Display:wght@400;500&display=swap"
	parsedURL, err := url.Parse(u)
	if err != nil {
		t.Fatalf("error parsing URL: %v", err)
	}

	stylesheet := &models.PageReport{URL: u, ParsedURL: parsedURL, StatusCode: 200, MediaType: "text/css", UsedAsStylesheet: true}
	if reporter.Callback(stylesheet, &html.Node{}, &http.Header{}) {
		t.Errorf("TestIncorrectMediaTypeStylesheet: text/css stylesheet should not be reported")
	}

	wrongType := &models.PageReport{URL: u, ParsedURL: parsedURL, StatusCode: 200, MediaType: "text/plain", UsedAsStylesheet: true}
	if !reporter.Callback(wrongType, &html.Node{}, &http.Header{}) {
		t.Errorf("TestIncorrectMediaTypeStylesheet: stylesheet served as text/plain should be reported")
	}

	pageURL, _ := url.Parse("https://example.com/about")
	notStylesheet := &models.PageReport{URL: pageURL.String(), ParsedURL: pageURL, StatusCode: 200, MediaType: "text/css"}
	if !reporter.Callback(notStylesheet, &html.Node{}, &http.Header{}) {
		t.Errorf("TestIncorrectMediaTypeStylesheet: page served as text/css should be reported")
	}
}

// Redirects have no body or media type, .mjs modules are JavaScript and third party
// resources can't be checked against their (often missing) extension: none of them is
// reported. A site resource served with the wrong type is still reported.
func TestIncorrectMediaTypeRedirectsModulesAndExternal(t *testing.T) {
	reporter := page.NewIncorrectMediaTypeReporter()

	newReport := func(u, mediaType string, status int, external bool) *models.PageReport {
		parsedURL, err := url.Parse(u)
		if err != nil {
			t.Fatalf("error parsing URL: %v", err)
		}
		return &models.PageReport{URL: u, ParsedURL: parsedURL, MediaType: mediaType, StatusCode: status, External: external}
	}

	notReported := []*models.PageReport{
		newReport("https://example.com/contacto", "", 308, false),
		newReport("https://example.com/missing.png", "text/html", 404, false),
		newReport("https://example.com/assets/js/home.mjs", "application/javascript", 200, false),
		newReport("https://example.com/assets/js/site.mjs", "text/javascript", 200, false),
		newReport("https://images.unsplash.com/photo-1494790108377?auto=format&w=200", "image/jpeg", 200, true),
		newReport("https://static.cloudflareinsights.com/beacon.min.js/vce7018", "text/javascript", 200, true),
	}
	for _, p := range notReported {
		if reporter.Callback(p, &html.Node{}, &http.Header{}) {
			t.Errorf("%s (%d %q) should not be reported", p.URL, p.StatusCode, p.MediaType)
		}
	}

	reported := []*models.PageReport{
		newReport("https://example.com/assets/img/photo.png", "text/plain", 200, false),
		newReport("https://example.com/assets/js/site.mjs", "text/plain", 200, false),
		newReport("https://example.com/page", "", 200, false),
	}
	for _, p := range reported {
		if !reporter.Callback(p, &html.Node{}, &http.Header{}) {
			t.Errorf("%s (%d %q) should be reported", p.URL, p.StatusCode, p.MediaType)
		}
	}
}
