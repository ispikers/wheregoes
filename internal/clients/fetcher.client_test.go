package clients

import (
	"context"
	"net/http"
	"net/http/httptest"
	"net/netip"
	"strings"
	"testing"
	"time"
)

func TestHttpFetcherClient_Fetch(t *testing.T) {
	tests := []struct {
		name             string
		serverResponse   func(w http.ResponseWriter, r *http.Request)
		expectedStatus   int
		expectError      bool
		checkHeaders     bool
		expectedLocation string
	}{
		{
			name: "successful request with 200 status",
			serverResponse: func(w http.ResponseWriter, r *http.Request) {
				w.Header().Set("Content-Type", "text/html")
				w.WriteHeader(http.StatusOK)
				_, _ = w.Write([]byte("Hello World"))
			},
			expectedStatus: http.StatusOK,
			expectError:    false,
			checkHeaders:   true,
		},
		{
			name: "redirect response with location header",
			serverResponse: func(w http.ResponseWriter, r *http.Request) {
				w.Header().Set("Location", "https://example.com/redirected")
				w.WriteHeader(http.StatusFound)
			},
			expectedStatus:   http.StatusFound,
			expectError:      false,
			checkHeaders:     true,
			expectedLocation: "https://example.com/redirected",
		},
		{
			name: "404 not found",
			serverResponse: func(w http.ResponseWriter, r *http.Request) {
				w.WriteHeader(http.StatusNotFound)
			},
			expectedStatus: http.StatusNotFound,
			expectError:    false,
		},
		{
			name: "500 internal server error",
			serverResponse: func(w http.ResponseWriter, r *http.Request) {
				w.WriteHeader(http.StatusInternalServerError)
			},
			expectedStatus: http.StatusInternalServerError,
			expectError:    false,
		},
		{
			name: "request error - invalid URL",
			serverResponse: func(w http.ResponseWriter, r *http.Request) {
				// This won't be called since we'll use an invalid URL
			},
			expectedStatus: 0,
			expectError:    true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var url string
			if tt.name == "request error - invalid URL" {
				url = "invalid://url"
			} else {
				server := httptest.NewServer(http.HandlerFunc(tt.serverResponse))
				defer server.Close()
				url = server.URL
			}

			client := NewHttpFetcherClient()
			ctx := context.Background()

			response, err := client.Fetch(ctx, url)

			if tt.expectError && err == nil {
				t.Errorf("expected error but got none")
			}
			if !tt.expectError && err != nil {
				t.Errorf("unexpected error: %v", err)
			}

			if !tt.expectError {
				if response.StatusCode != tt.expectedStatus {
					t.Errorf("expected status code %d, got %d", tt.expectedStatus, response.StatusCode)
				}

				if tt.checkHeaders && response.Headers == nil {
					t.Errorf("expected headers to be present")
				}

				if tt.expectedLocation != "" {
					location := response.Headers.Get("Location")
					if location != tt.expectedLocation {
						t.Errorf("expected Location header %s, got %s", tt.expectedLocation, location)
					}
				}
			}
		})
	}
}

func TestHttpFetcherClient_FetchWithContext(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		time.Sleep(200 * time.Millisecond)
		w.WriteHeader(http.StatusOK)
	}))
	defer server.Close()

	client := NewHttpFetcherClient()
	ctx, cancel := context.WithTimeout(context.Background(), 100*time.Millisecond)
	defer cancel()

	_, err := client.Fetch(ctx, server.URL)
	if err == nil {
		t.Errorf("expected timeout error but got none")
	}
}

func TestHttpFetcherClient_RequestHeaders(t *testing.T) {
	var receivedUserAgent, receivedAccept string
	
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		receivedUserAgent = r.Header.Get("User-Agent")
		receivedAccept = r.Header.Get("Accept")
		w.WriteHeader(http.StatusOK)
	}))
	defer server.Close()

	client := NewHttpFetcherClient()
	ctx := context.Background()

	_, err := client.Fetch(ctx, server.URL)
	if err != nil {
		t.Errorf("unexpected error: %v", err)
	}

	if receivedUserAgent != "wheregoes" {
		t.Errorf("expected User-Agent 'wheregoes', got '%s'", receivedUserAgent)
	}

	if receivedAccept != "*/*" {
		t.Errorf("expected Accept '*/*', got '%s'", receivedAccept)
	}
}

func TestHttpFetcherClient_InvalidURL(t *testing.T) {
	client := NewHttpFetcherClient()
	ctx := context.Background()

	_, err := client.Fetch(ctx, "invalid-url")
	if err == nil {
		t.Errorf("expected error for invalid URL but got none")
	}
}

func TestHttpFetcherClient_RedirectNotFollowed(t *testing.T) {
	redirectServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Location", "/redirected")
		w.WriteHeader(http.StatusFound)
	}))
	defer redirectServer.Close()

	client := NewHttpFetcherClient()
	ctx := context.Background()

	response, err := client.Fetch(ctx, redirectServer.URL)
	if err != nil {
		t.Errorf("unexpected error: %v", err)
	}

	if response.StatusCode != http.StatusFound {
		t.Errorf("expected status code %d, got %d", http.StatusFound, response.StatusCode)
	}
}

func TestPublicHttpFetcherClient_RefusesLoopback(t *testing.T) {
	reached := false
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		reached = true
	}))
	defer server.Close()

	_, err := NewPublicHttpFetcherClient().Fetch(context.Background(), server.URL)
	if err == nil || !strings.Contains(err.Error(), "non-public address") {
		t.Errorf("expected non-public address error, got %v", err)
	}
	if reached {
		t.Errorf("expected the server not to be reached")
	}
}

func TestIsPublicAddr(t *testing.T) {
	tests := map[string]bool{
		"1.1.1.1":              true,
		"172.32.0.1":           true,
		"2606:4700:4700::1111": true,
		"0.0.0.0":              false,
		"10.0.0.1":             false,
		"100.64.0.1":           false,
		"127.0.0.1":            false,
		"169.254.169.254":      false,
		"172.18.0.2":           false,
		"192.168.1.1":          false,
		"255.255.255.255":      false,
		"::":                   false,
		"::1":                  false,
		"::ffff:10.0.0.1":      false,
		"64:ff9b::a00:1":       false,
		"fd00::1":              false,
		"fe80::1":              false,
	}

	for addr, want := range tests {
		if got := isPublicAddr(netip.MustParseAddr(addr)); got != want {
			t.Errorf("isPublicAddr(%s) = %v, want %v", addr, got, want)
		}
	}
}

func TestNewFetcherClientFromEnv(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {}))
	defer server.Close()

	tests := []struct {
		env                   string
		disableLocalByDefault bool
		wantLocalAllowed      bool
	}{
		{"", false, true},
		{"", true, false},
		{"true", false, false},
		{"false", true, true},
	}

	for _, tt := range tests {
		t.Setenv("DISABLE_LOCAL", tt.env)
		client, err := NewFetcherClientFromEnv(tt.disableLocalByDefault)
		if err != nil {
			t.Fatalf("DISABLE_LOCAL=%q: unexpected error: %v", tt.env, err)
		}
		_, err = client.Fetch(context.Background(), server.URL)
		if allowed := err == nil; allowed != tt.wantLocalAllowed {
			t.Errorf("DISABLE_LOCAL=%q, default %v: local allowed = %v, want %v", tt.env, tt.disableLocalByDefault, allowed, tt.wantLocalAllowed)
		}
	}

	t.Setenv("DISABLE_LOCAL", "ture")
	if _, err := NewFetcherClientFromEnv(false); err == nil {
		t.Error("expected an error for an invalid DISABLE_LOCAL value")
	}
}
