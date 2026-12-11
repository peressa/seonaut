package crawler_test

import (
	"encoding/base64"
	"fmt"
	"net/http"
	"testing"
	"time"

	"github.com/stjudewashere/seonaut/internal/crawler"
)

type mockClient struct {
	lastRequest *http.Request
	ForceError  bool
}

type requestFunc func(*http.Request) (*http.Response, error)

func (f requestFunc) Do(req *http.Request) (*http.Response, error) {
	return f(req)
}

func TestRequestIntervalIsSharedByGETAndHEADForSelectedHosts(t *testing.T) {
	const interval = 25 * time.Millisecond
	entered := make(chan string, 3)
	finishFirst := make(chan struct{}, 1)
	defer close(finishFirst)
	client := crawler.NewBasicClient(&crawler.ClientOptions{
		RequestInterval: interval,
		IntervalHosts:   []string{"sumaveritas.ong", "www.sumaveritas.ong"},
	}, requestFunc(func(req *http.Request) (*http.Response, error) {
		entered <- req.URL.Hostname()
		if req.Method == http.MethodGet {
			<-finishFirst
		}
		return &http.Response{StatusCode: http.StatusOK}, nil
	}))
	errs := make(chan error, 3)
	go func() { _, err := client.Get("https://sumaveritas.ong/robots.txt"); errs <- err }()
	if got := <-entered; got != "sumaveritas.ong" {
		t.Fatalf("first request went to %s", got)
	}
	go func() { _, err := client.Head("https://www.sumaveritas.ong/sitemap.xml"); errs <- err }()
	go func() { _, err := client.Head("https://example.org/"); errs <- err }()

	select {
	case got := <-entered:
		if got != "example.org" {
			t.Fatalf("request to %s should have waited for the in-flight GET", got)
		}
	case <-time.After(time.Second):
		t.Fatal("the unrelated host waited behind the limited host")
	}
	finishedAt := time.Now()
	finishFirst <- struct{}{}
	select {
	case got := <-entered:
		if elapsed := time.Since(finishedAt); got != "www.sumaveritas.ong" || elapsed < interval {
			t.Fatalf("unexpected next request to %s after %s", got, elapsed)
		}
	case <-time.After(time.Second):
		t.Fatal("the waiting HEAD request did not run")
	}
	for range 3 {
		if err := <-errs; err != nil {
			t.Fatal(err)
		}
	}
}

func TestRateLimitedRequestsRetryOnlyForSelectedHosts(t *testing.T) {
	for _, tc := range []struct {
		name, host, retryAfter string
		statuses               []int
		wantCalls, wantStatus  int
	}{
		{"recovers", "sumaveritas.ong", "0", []int{429, 200}, 2, 200},
		{"exhausts retries", "sumaveritas.ong", "0", []int{429, 429, 429}, 3, 429},
		{"honors long wait", "sumaveritas.ong", "120", []int{429}, 1, 429},
		{"does not retry other hosts", "example.org", "0", []int{429}, 1, 429},
	} {
		t.Run(tc.name, func(t *testing.T) {
			calls := 0
			client := crawler.NewBasicClient(&crawler.ClientOptions{
				RequestInterval: time.Millisecond,
				IntervalHosts:   []string{"sumaveritas.ong"},
			}, requestFunc(func(req *http.Request) (*http.Response, error) {
				if calls >= len(tc.statuses) {
					t.Fatalf("unexpected request to %s", req.URL)
				}
				status := tc.statuses[calls]
				calls++
				return &http.Response{
					StatusCode: status,
					Header:     http.Header{"Retry-After": {tc.retryAfter}},
					Body:       http.NoBody,
				}, nil
			}))
			result, err := client.Get("https://" + tc.host + "/")
			if err != nil {
				t.Fatal(err)
			}
			if got := result.Response.StatusCode; got != tc.wantStatus || calls != tc.wantCalls {
				t.Fatalf("got status %d after %d calls, want %d after %d calls", got, calls, tc.wantStatus, tc.wantCalls)
			}
		})
	}
}

func (m *mockClient) Do(req *http.Request) (*http.Response, error) {
	m.lastRequest = req

	if m.ForceError {
		return nil, fmt.Errorf("mock error")
	}

	return &http.Response{
		StatusCode: http.StatusOK,
	}, nil
}

// Test user agent in Get requests.
func TestGetUserAgent(t *testing.T) {
	testUA := "TEST_UA"
	options := &crawler.ClientOptions{
		UserAgent: testUA,
	}

	mockClient := &mockClient{}
	client := crawler.NewBasicClient(options, mockClient)

	_, err := client.Get("http://example.com")
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	if mockClient.lastRequest == nil {
		t.Fatalf("expected a request to be made, but it was nil")
	}

	ua := mockClient.lastRequest.Header.Get("User-Agent")
	if ua != testUA {
		t.Errorf("expected User-Agent to be %s, got '%s'", testUA, ua)
	}
}

// Test user agent in Head requests.
func TestHeadUserAgent(t *testing.T) {
	testUA := "TEST_UA"
	options := &crawler.ClientOptions{
		UserAgent: testUA,
	}

	mockClient := &mockClient{}
	client := crawler.NewBasicClient(options, mockClient)

	_, err := client.Head("http://example.com")
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	if mockClient.lastRequest == nil {
		t.Fatalf("expected a request to be made, but it was nil")
	}

	ua := mockClient.lastRequest.Header.Get("User-Agent")
	if ua != testUA {
		t.Errorf("expected User-Agent to be %s, got '%s'", testUA, ua)
	}
}

// Test Basic Auth headers are sent for valid domains.
func TestBasicAuthHeadersSent(t *testing.T) {
	authUser := "user"
	authPass := "pass"
	options := &crawler.ClientOptions{
		UserAgent:        "TEST_UA",
		BasicAuthDomains: []string{"example.com"},
		AuthUser:         authUser,
		AuthPass:         authPass,
	}

	mockClient := &mockClient{}
	client := crawler.NewBasicClient(options, mockClient)

	_, err := client.Get("http://example.com")
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	if mockClient.lastRequest == nil {
		t.Fatalf("expected a request to be made, but it was nil")
	}

	authHeader := mockClient.lastRequest.Header.Get("Authorization")
	expectedAuth := "Basic " + base64.StdEncoding.EncodeToString([]byte(authUser+":"+authPass))
	if authHeader != expectedAuth {
		t.Errorf("expected Authorization header to be %s, got '%s'", expectedAuth, authHeader)
	}
}

// Test Basic Auth headers are not sent for domains not in the BasicAuthDomains list.
func TestBasicAuthHeadersNotSent(t *testing.T) {
	options := &crawler.ClientOptions{
		UserAgent:        "TEST_UA",
		BasicAuthDomains: []string{}, // No domains for Basic Auth
		AuthUser:         "user",
		AuthPass:         "pass",
	}

	mockClient := &mockClient{}
	client := crawler.NewBasicClient(options, mockClient)

	_, err := client.Get("http://example.com")
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	if mockClient.lastRequest == nil {
		t.Fatalf("expected a request to be made, but it was nil")
	}

	authHeader := mockClient.lastRequest.Header.Get("Authorization")
	if authHeader != "" {
		t.Errorf("expected no Authorization header, got '%s'", authHeader)
	}
}

// Test client error.
func TestHTTPError(t *testing.T) {
	options := &crawler.ClientOptions{}

	mockClient := &mockClient{ForceError: true}
	client := crawler.NewBasicClient(options, mockClient)

	_, err := client.Get("http://example.com")
	if err == nil {
		t.Fatal("expected an error, got none")
	}
}

// Test UA name
func TestUAName(t *testing.T) {
	table := []struct {
		UA   string
		Name string
	}{
		{"Mozilla/5.0 (compatible; SEOnautBot/1.0; +https://seonaut.org/bot)", "SEOnautBot"},
		{"Mozilla/5.0 AppleWebKit/537.36 (KHTML, like Gecko; compatible; Googlebot/2.1; +http://www.google.com/bot.html) Chrome/W.X.Y.Z Safari/537.36", "Googlebot"},
		{"Mozilla/5.0 AppleWebKit/537.36 (KHTML, like Gecko; compatible; Bingbot/2.0; +http://www.bing.com/bingbot.htm) Chrome/W.X.Y.Z Safari/537.36", "Bingbot"},
	}

	for _, e := range table {
		options := &crawler.ClientOptions{
			UserAgent: e.UA,
		}

		mockClient := &mockClient{ForceError: true}
		client := crawler.NewBasicClient(options, mockClient)

		if client.GetUAName() != e.Name {
			t.Errorf("Expected UA name: %s got: %s", e.Name, client.GetUAName())
		}

	}
}
