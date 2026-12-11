package models

import (
	"net/http"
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

// IsVerificationBlocked returns true for the status codes a third party site answers
// when it refuses automated checks: 403 Forbidden and 429 Too Many Requests (bot
// protection, as hilton.com does) and LinkedIn's 999. The link could not be verified,
// it is not reported as broken.
func IsVerificationBlocked(statusCode int) bool {
	return statusCode == http.StatusForbidden || statusCode == http.StatusTooManyRequests ||
		statusCode == StatusVerificationBlocked
}
