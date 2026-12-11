package page_test

import (
	"net/http"
	"net/url"
	"testing"

	"github.com/stjudewashere/seonaut/internal/issues/errors"
	"github.com/stjudewashere/seonaut/internal/issues/page"
	"github.com/stjudewashere/seonaut/internal/models"

	"golang.org/x/net/html"
)

// Test the TooManyLinks reporter with a pageReport that does not have too many links.
// The reporter should not report the issue.
func TestTooManyLinksNoIssues(t *testing.T) {
	pageReport := &models.PageReport{
		Crawled:    true,
		MediaType:  "text/html",
		StatusCode: 200,
	}

	for i := 0; i <= 10; i++ {
		pageReport.Links = append(pageReport.Links, models.Link{})
	}

	reporter := page.NewTooManyLinksReporter()
	if reporter.ErrorType != errors.ErrorTooManyLinks {
		t.Errorf("TestNoIssues: error type is not correct")
	}

	reportsIssue := reporter.Callback(pageReport, &html.Node{}, &http.Header{})

	if reportsIssue == true {
		t.Errorf("TestTooManyLinksNoIssues: reportsIssue should be false")
	}
}

// Test the TooManyLinks reporter with a pageReport that has too many links.
// The reporter should report the issue.
func TestTooManyLinksIssues(t *testing.T) {
	pageReport := &models.PageReport{
		Crawled:    true,
		MediaType:  "text/html",
		StatusCode: 200,
	}

	for i := 0; i <= 110; i++ {
		pageReport.Links = append(pageReport.Links, models.Link{})
	}

	reporter := page.NewTooManyLinksReporter()
	if reporter.ErrorType != errors.ErrorTooManyLinks {
		t.Errorf("TestNoIssues: error type is not correct")
	}

	reportsIssue := reporter.Callback(pageReport, &html.Node{}, &http.Header{})

	if reportsIssue == false {
		t.Errorf("TestTooManyLinksIssues: reportsIssue should be true")
	}
}

// Test the InternalNoFollowLinks reporter with a pageReport that does not have links with
// the nofollow attribute. The reporter should not report the issue.
func TestInternalNoFollowLinksNoIssues(t *testing.T) {
	pageReport := &models.PageReport{
		Crawled:    true,
		MediaType:  "text/html",
		StatusCode: 200,
	}

	pageReport.Links = append(pageReport.Links, models.Link{})

	reporter := page.NewInternalNoFollowLinksReporter()
	if reporter.ErrorType != errors.ErrorInternalNoFollow {
		t.Errorf("TestNoIssues: error type is not correct")
	}

	reportsIssue := reporter.Callback(pageReport, &html.Node{}, &http.Header{})

	if reportsIssue == true {
		t.Errorf("TestInternalNoFollowLinksNoIssues: reportsIssue should be false")
	}
}

// Test the InternalNoFollowLinks reporter with a pageReport that has links with
// the nofollow attribute. The reporter should report the issue.
func TestInternalNoFollowLinksIssues(t *testing.T) {
	pageReport := &models.PageReport{
		Crawled:    true,
		MediaType:  "text/html",
		StatusCode: 200,
	}

	pageReport.InternalLinks = append(pageReport.InternalLinks, models.InternalLink{Link: models.Link{NoFollow: true}})

	reporter := page.NewInternalNoFollowLinksReporter()
	if reporter.ErrorType != errors.ErrorInternalNoFollow {
		t.Errorf("TestNoIssues: error type is not correct")
	}

	reportsIssue := reporter.Callback(pageReport, &html.Node{}, &http.Header{})

	if reportsIssue == false {
		t.Errorf("TestInternalNoFollowLinksIssues: reportsIssue should be true")
	}
}

// Test the InternalNoFollowLinks reporter with a pageReport that has the
// nofollow meta tag and links without. The reporter should take the links
// as nofollow links and report the issue.
func TestInternalNoFollowMetaLinksIssues(t *testing.T) {
	pageReport := &models.PageReport{
		Crawled:    true,
		MediaType:  "text/html",
		StatusCode: 200,
		Nofollow:   true, // PageReport is nofollow
	}

	// The link should be reported as nofollow even if it doesn't have
	// the nofollow attribute because the pageReport itself is nofollow.
	pageReport.InternalLinks = append(pageReport.InternalLinks, models.InternalLink{})

	reporter := page.NewInternalNoFollowLinksReporter()
	if reporter.ErrorType != errors.ErrorInternalNoFollow {
		t.Errorf("TestNoIssues: error type is not correct")
	}

	reportsIssue := reporter.Callback(pageReport, &html.Node{}, &http.Header{})

	if reportsIssue == false {
		t.Errorf("reportsIssue should be true")
	}
}

// Test the ExternalLinkWitoutNoFollow reporter with a pageReport that does not have external
// links without the nofollow attribute. The reporter should not report the issue.
func TestExternalLinkWitoutNoFollowNoIssues(t *testing.T) {
	pageReport := &models.PageReport{
		Crawled:    true,
		MediaType:  "text/html",
		StatusCode: 200,
	}

	pageReport.ExternalLinks = append(pageReport.ExternalLinks, models.Link{NoFollow: true})

	reporter := page.NewExternalLinkWitoutNoFollowReporter()
	if reporter.ErrorType != errors.ErrorExternalWithoutNoFollow {
		t.Errorf("TestNoIssues: error type is not correct")
	}

	reportsIssue := reporter.Callback(pageReport, &html.Node{}, &http.Header{})

	if reportsIssue == true {
		t.Errorf("TestExternalLinkWitoutNoFollowNoIssues: reportsIssue should be false")
	}
}

// Test the ExternalLinkWitoutNoFollow reporter with a pageReport that has external
// links without the nofollow attribute. The reporter should report the issue.
func TestExternalLinkWitoutNoFollowIssues(t *testing.T) {
	pageReport := &models.PageReport{
		Crawled:    true,
		MediaType:  "text/html",
		StatusCode: 200,
	}

	pageReport.ExternalLinks = append(pageReport.ExternalLinks, models.Link{})

	reporter := page.NewExternalLinkWitoutNoFollowReporter()
	if reporter.ErrorType != errors.ErrorExternalWithoutNoFollow {
		t.Errorf("TestNoIssues: error type is not correct")
	}

	reportsIssue := reporter.Callback(pageReport, &html.Node{}, &http.Header{})

	if reportsIssue == false {
		t.Errorf("TestExternalLinkWitoutNoFollowIssues: reportsIssue should be true")
	}
}

// Test the ExternalLinkWitoutNoFollow reporter with a pageReport that has the nofollow
// meta tag and links without the nofollow attribute. The reporter should not report the issue.
func TestExternalLinkNoFollowMetaNoIssues(t *testing.T) {
	pageReport := &models.PageReport{
		Crawled:    true,
		MediaType:  "text/html",
		StatusCode: 200,
		Nofollow:   true,
	}

	pageReport.ExternalLinks = append(pageReport.ExternalLinks, models.Link{})

	reporter := page.NewExternalLinkWitoutNoFollowReporter()
	if reporter.ErrorType != errors.ErrorExternalWithoutNoFollow {
		t.Errorf("TestNoIssues: error type is not correct")
	}

	reportsIssue := reporter.Callback(pageReport, &html.Node{}, &http.Header{})

	if reportsIssue == true {
		t.Errorf("reportsIssue should be false")
	}
}

// Test the HTTPLinks reporter with a pageReport that does not have links with the http scheme.
// The reporter should not report the issue.
func TestHTTPLinksNoIssues(t *testing.T) {
	pageReport := &models.PageReport{
		Crawled:    true,
		MediaType:  "text/html",
		StatusCode: 200,
	}

	u := "https://example.com"

	parsedURL, err := url.Parse(u)
	if err != nil {
		t.Errorf("%v", err)
	}

	link := models.Link{
		URL:       u,
		ParsedURL: parsedURL,
	}

	pageReport.Links = append(pageReport.Links, link)

	reporter := page.NewHTTPLinksReporter()
	if reporter.ErrorType != errors.ErrorHTTPLinks {
		t.Errorf("TestNoIssues: error type is not correct")
	}

	reportsIssue := reporter.Callback(pageReport, &html.Node{}, &http.Header{})

	if reportsIssue == true {
		t.Errorf("TestHTTPLinksNoIssues: reportsIssue should be false")
	}
}

// Test the HTTPLinks reporter with a pageReport that has links with the http scheme.
// The reporter should not report the issue.
func TestHTTPLinksIssues(t *testing.T) {
	pageReport := &models.PageReport{
		Crawled:    true,
		MediaType:  "text/html",
		StatusCode: 200,
	}

	u := "http://example.com"

	parsedURL, err := url.Parse(u)
	if err != nil {
		t.Errorf("%v", err)
	}

	link := models.Link{
		URL:       u,
		ParsedURL: parsedURL,
	}

	pageReport.Links = append(pageReport.Links, link)

	reporter := page.NewHTTPLinksReporter()
	if reporter.ErrorType != errors.ErrorHTTPLinks {
		t.Errorf("TestNoIssues: error type is not correct")
	}

	reportsIssue := reporter.Callback(pageReport, &html.Node{}, &http.Header{})

	if reportsIssue == false {
		t.Errorf("TestHTTPLinksIssues: reportsIssue should be true")
	}
}

// Test the Deadend reporter with a pageReport that has links.
// The reporter should not report the issue.
func TestDeadendNoIssues(t *testing.T) {
	pageReport := &models.PageReport{
		Crawled:    true,
		MediaType:  "text/html",
		StatusCode: 200,
	}

	u := "https://example.com"

	parsedURL, err := url.Parse(u)
	if err != nil {
		t.Errorf("%v", err)
	}

	link := models.Link{
		URL:       u,
		ParsedURL: parsedURL,
	}

	pageReport.Links = append(pageReport.Links, link)

	reporter := page.NewDeadendReporter()
	if reporter.ErrorType != errors.ErrorDeadend {
		t.Errorf("TestNoIssues: error type is not correct")
	}

	reportsIssue := reporter.Callback(pageReport, &html.Node{}, &http.Header{})

	if reportsIssue == true {
		t.Errorf("TestHTTPLinksIssues: reportsIssue should be false")
	}
}

// Test the Deadend reporter with a pageReport that does not have links.
// The reporter should not report the issue.
func TestDeadendIssues(t *testing.T) {
	pageReport := &models.PageReport{
		Crawled:    true,
		MediaType:  "text/html",
		StatusCode: 200,
	}

	reporter := page.NewDeadendReporter()
	if reporter.ErrorType != errors.ErrorDeadend {
		t.Errorf("TestNoIssues: error type is not correct")
	}

	reportsIssue := reporter.Callback(pageReport, &html.Node{}, &http.Header{})

	if reportsIssue == false {
		t.Errorf("TestHTTPLinksIssues: reportsIssue should be true")
	}
}

// Test the NewExternalLinkRedirect reporter with a pageReport that has external
// links without redirect issues. The reporter should not report the issue.
func TestExternalLinkRedirectNoIssues(t *testing.T) {
	pageReport := &models.PageReport{
		Crawled:    true,
		MediaType:  "text/html",
		StatusCode: 200,
	}

	pageReport.ExternalLinks = append(pageReport.ExternalLinks, models.Link{})
	pageReport.ExternalLinks = append(pageReport.ExternalLinks, models.Link{
		StatusCode: 200,
	})

	reporter := page.NewExternalLinkRedirectReporter()
	if reporter.ErrorType != errors.ErrorExternalLinkRedirect {
		t.Errorf("TestNoIssues: error type is not correct")
	}

	reportsIssue := reporter.Callback(pageReport, &html.Node{}, &http.Header{})

	if reportsIssue == true {
		t.Errorf("TestExternalLinkRedirectNoIssues: reportsIssue should be false")
	}
}

// Test the NewExternalLinkRedirect reporter with a pageReport that has external
// links with redirect issues. The reporter should report the issue.
func TestExternalLinkRedirectIssues(t *testing.T) {
	pageReport := &models.PageReport{
		Crawled:    true,
		MediaType:  "text/html",
		StatusCode: 200,
	}

	pageReport.ExternalLinks = append(pageReport.ExternalLinks, models.Link{})
	pageReport.ExternalLinks = append(pageReport.ExternalLinks, models.Link{
		StatusCode: 301,
	})

	reporter := page.NewExternalLinkRedirectReporter()
	if reporter.ErrorType != errors.ErrorExternalLinkRedirect {
		t.Errorf("TestNoIssues: error type is not correct")
	}

	reportsIssue := reporter.Callback(pageReport, &html.Node{}, &http.Header{})

	if reportsIssue == false {
		t.Errorf("TestExternalLinkRedirectIssues: reportsIssue should be true")
	}
}

// Test the NewExternalLinkBroken reporter with a pageReport that has valid
// external links. The reporter should not report the issue.
func TestExternalLinkBrokenNoIssues(t *testing.T) {
	pageReport := &models.PageReport{
		Crawled:    true,
		MediaType:  "text/html",
		StatusCode: 200,
	}

	pageReport.ExternalLinks = append(pageReport.ExternalLinks, models.Link{})
	pageReport.ExternalLinks = append(pageReport.ExternalLinks, models.Link{
		StatusCode: 200,
	})

	reporter := page.NewExternalLinkBrokenReporter()
	if reporter.ErrorType != errors.ErrorExternalLinkBroken {
		t.Errorf("TestNoIssues: error type is not correct")
	}

	reportsIssue := reporter.Callback(pageReport, &html.Node{}, &http.Header{})

	if reportsIssue == true {
		t.Errorf("TestExternalLinkBrokenNoIssues: reportsIssue should be false")
	}
}

// Test the NewExternalLinkBroken reporter with a pageReport that has broken
// external links. The reporter should report the issue.
func TestExternalLinkBrokenIssues(t *testing.T) {
	pageReport := &models.PageReport{
		Crawled:    true,
		MediaType:  "text/html",
		StatusCode: 200,
	}

	pageReport.ExternalLinks = append(pageReport.ExternalLinks, models.Link{})
	pageReport.ExternalLinks = append(pageReport.ExternalLinks, models.Link{
		StatusCode: 400,
	})

	reporter := page.NewExternalLinkBrokenReporter()
	if reporter.ErrorType != errors.ErrorExternalLinkBroken {
		t.Errorf("TestNoIssues: error type is not correct")
	}

	reportsIssue := reporter.Callback(pageReport, &html.Node{}, &http.Header{})

	if reportsIssue == false {
		t.Errorf("TestExternalLinkBrokenIssues: reportsIssue should be true")
	}

	pageReport.ExternalLinks = []models.Link{{StatusCode: -1}, {}}

	reportsIssue = reporter.Callback(pageReport, &html.Node{}, &http.Header{})

	if reportsIssue == false {
		t.Errorf("TestExternalLinkBrokenIssues: reportsIssue should be true")
	}
}

// TestLocalhostLinks tests localhost links with different configurations.
// If the pageReport's URL is localhost the issues should not be reported.
func TestLocalhostLinks(t *testing.T) {
	exampleURL, err := url.Parse("https://example.com")
	if err != nil {
		t.Fatalf("error parsing url %v", err)
	}

	parsedLocalhostURL, err := url.Parse("https://localhost/example")
	if err != nil {
		t.Fatalf("error parsing url %v", err)
	}

	parsedLocalIPURL, err := url.Parse("https://127.0.0.1/example")
	if err != nil {
		t.Fatalf("error parsing url %v", err)
	}

	reporter := page.NewLocalhostLinksReporter()
	if reporter.ErrorType != errors.ErrorLocalhostLinks {
		t.Errorf("TestNoIssues: error type is not correct")
	}

	table := []struct {
		pageReportURL *url.URL
		url           *url.URL
		want          bool
	}{
		{exampleURL, parsedLocalhostURL, true},
		{exampleURL, parsedLocalIPURL, true},
		{parsedLocalIPURL, parsedLocalIPURL, false},
		{exampleURL, exampleURL, false},
	}

	for _, u := range table {
		pageReport := &models.PageReport{
			Crawled:    true,
			MediaType:  "text/html",
			StatusCode: 200,
			ParsedURL:  u.pageReportURL,
		}

		pageReport.ExternalLinks = append(pageReport.ExternalLinks, models.Link{ParsedURL: u.url})

		reportsIssue := reporter.Callback(pageReport, &html.Node{}, &http.Header{})
		if reportsIssue != u.want {
			t.Errorf("reportsIssue should be %v got %v", u.want, reportsIssue)
		}
	}

}

// LinkedIn answers 999 to every automated client: that is a blocked verification,
// not a broken link. Real 404s and failed requests must still be reported.
func TestExternalLinkBrokenVerificationBlocked(t *testing.T) {
	reporter := page.NewExternalLinkBrokenReporter()

	newPage := func(status int) *models.PageReport {
		return &models.PageReport{
			Crawled:       true,
			MediaType:     "text/html",
			StatusCode:    200,
			ExternalLinks: []models.Link{{URL: "https://www.linkedin.com/in/someone/", StatusCode: status}},
		}
	}

	if reporter.Callback(newPage(models.StatusVerificationBlocked), &html.Node{}, &http.Header{}) {
		t.Errorf("TestExternalLinkBrokenVerificationBlocked: 999 should not be reported as broken")
	}
	for _, status := range []int{403, 429} {
		if reporter.Callback(newPage(status), &html.Node{}, &http.Header{}) {
			t.Errorf("TestExternalLinkBrokenVerificationBlocked: bot protection %d should not be reported as broken", status)
		}
	}

	for _, status := range []int{404, 410, 500, -1} {
		if !reporter.Callback(newPage(status), &html.Node{}, &http.Header{}) {
			t.Errorf("TestExternalLinkBrokenVerificationBlocked: status %d should be reported as broken", status)
		}
	}
}

// WhatsApp click-to-chat links (wa.me) always redirect and Instagram redirects robots
// to its login page: neither is reported. Other external redirects, such as
// youtube.com to www.youtube.com, are still reported.
func TestExternalLinkRedirectExpectedHosts(t *testing.T) {
	reporter := page.NewExternalLinkRedirectReporter()

	newPage := func(links ...string) *models.PageReport {
		p := &models.PageReport{Crawled: true, MediaType: "text/html", StatusCode: 200}
		for _, l := range links {
			p.ExternalLinks = append(p.ExternalLinks, models.Link{URL: l, StatusCode: 302})
		}
		return p
	}

	expected := newPage("https://wa.me/542616018851", "https://www.instagram.com/grispoabogados/",
		"https://instagram.com/hotelhiltonmendoza/")
	if reporter.Callback(expected, &html.Node{}, &http.Header{}) {
		t.Errorf("wa.me and instagram.com redirects should not be reported")
	}

	real := newPage("https://wa.me/542616018851", "https://youtube.com/@sumaveritas")
	if !reporter.Callback(real, &html.Node{}, &http.Header{}) {
		t.Errorf("youtube.com redirect should be reported")
	}

	// A look-alike host is not excluded.
	lookAlike := newPage("https://notwa.me/123")
	if !reporter.Callback(lookAlike, &html.Node{}, &http.Header{}) {
		t.Errorf("notwa.me redirect should be reported")
	}
}
