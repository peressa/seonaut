package models

import (
	"net/url"
)

type PageReport struct {
	Id                 int64
	URL                string
	ParsedURL          *url.URL
	RedirectURL        string
	Refresh            string
	StatusCode         int
	ContentType        string
	MediaType          string
	Lang               string
	Title              string
	Description        string
	Robots             string
	Noindex            bool
	Nofollow           bool
	Canonical          string
	H1                 string
	H2                 string
	Links              []Link
	ExternalLinks      []Link
	Words              int
	Hreflangs          []Hreflang
	Size               int64
	Images             []Image
	Scripts            []string
	Styles             []string
	Iframes            []string
	Audios             []string
	Videos             []Video
	BlockedByRobotstxt bool
	Crawled            bool
	InSitemap          bool
	InternalLinks      []InternalLink
	Depth              int
	BodyHash           string
	Timeout            bool
	TTFB               int

	// External is true for URLs that don't belong to the crawled site, such as
	// third party resources (fonts, analytics). It is set while crawling and
	// is not stored.
	External bool

	// UsedAsStylesheet is true when the URL was linked as a stylesheet in a crawled
	// page. It is set while crawling and is not stored.
	UsedAsStylesheet bool
}
