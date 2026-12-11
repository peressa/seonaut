package models

import (
	"net/url"
)

type Link struct {
	URL        string
	ParsedURL  *url.URL
	Rel        string
	Text       string
	External   bool
	NoFollow   bool
	Sponsored  bool
	UGC        bool
	StatusCode int
}

// StatusVerificationBlocked is the non standard status code LinkedIn returns to every
// automated client. The link could not be verified, but that doesn't mean it is broken.
const StatusVerificationBlocked = 999
