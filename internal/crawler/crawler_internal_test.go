package crawler_test

import (
	"net/url"
	"testing"

	"github.com/stjudewashere/seonaut/internal/crawler"
)

// IsInternal must accept the site's domain (with and without www) and reject
// third party hosts such as Google Fonts. Subdomains are internal only when the
// AllowSubdomains option is set.
func TestIsInternal(t *testing.T) {
	u, _ := url.Parse("https://example.com/")

	c := crawler.NewCrawler(u, &crawler.Options{}, &MockClient{})
	cases := map[string]bool{
		"example.com":          true,
		"www.example.com":      true,
		"blog.example.com":     false,
		"fonts.gstatic.com":    false,
		"fonts.googleapis.com": false,
	}
	for host, want := range cases {
		if got := c.IsInternal(host); got != want {
			t.Errorf("IsInternal(%q) = %v, want %v", host, got, want)
		}
	}

	c = crawler.NewCrawler(u, &crawler.Options{AllowSubdomains: true}, &MockClient{})
	if !c.IsInternal("blog.example.com") {
		t.Errorf("IsInternal: subdomain should be internal with AllowSubdomains")
	}
	if c.IsInternal("fonts.gstatic.com") {
		t.Errorf("IsInternal: third party host should be external with AllowSubdomains")
	}
}
