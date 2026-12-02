package contextdev

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/danielmiessler/fabric/internal/i18n"
)

func fixtureClient(t *testing.T, handler http.HandlerFunc) *Client {
	t.Helper()
	if _, err := i18n.Init("en"); err != nil {
		t.Fatal(err)
	}
	server := httptest.NewServer(handler)
	oldURL, oldClient := searchURL, httpClient
	searchURL = server.URL
	t.Cleanup(func() { searchURL, httpClient = oldURL, oldClient; server.Close() })
	client := NewClient()
	client.ApiKey.Value = "fixture-secret"
	return client
}

func TestOptionalConfiguration(t *testing.T) {
	if _, err := i18n.Init("en"); err != nil {
		t.Fatal(err)
	}
	client := NewClient()
	if client.GetName() != "Context.dev" || client.ApiKey.EnvVariable != "CONTEXT_DEV_API_KEY" || client.ApiKey.Required || !client.ApiKey.Sensitive {
		t.Fatal("provider does not use ordinary optional secret configuration")
	}
	if client.IsConfigured() {
		t.Fatal("unset optional provider is configured")
	}
	client.ApiKey.Value = "   "
	if client.IsConfigured() {
		t.Fatal("blank key is configured")
	}
	if httpClient.Timeout != 30*time.Second {
		t.Fatal("whole-request deadline is not 30 seconds")
	}
}

func TestSearchRequestAndHighlights(t *testing.T) {
	client := fixtureClient(t, func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost || r.URL.RawQuery != "" || r.Header.Get("Authorization") != "Bearer fixture-secret" || r.Header.Get("Content-Type") != "application/json" {
			t.Error("request method, credential boundary or media type is wrong")
		}
		var body struct {
			Query      string `json:"query"`
			NumResults int    `json:"numResults"`
			Highlights struct {
				Enabled bool `json:"enabled"`
			} `json:"highlightsOptions"`
		}
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil || body.Query != "Fabric research" || body.NumResults != 5 || !body.Highlights.Enabled {
			t.Error("native request does not ask for five results with Highlights")
		}
		fmt.Fprint(w, `{"results":[{"title":"","url":"https://example.com/","description":"summary","highlights":{"code":"SUCCESS","highlights":["first passage","second passage"]}}]}`)
	})
	got, err := client.Search("Fabric research")
	if err != nil || !strings.Contains(got, "https://example.com/") || !strings.Contains(got, "first passage\nsecond passage") || strings.Contains(got, "summary") {
		t.Fatalf("search did not preserve passages, URL and valid empty title: %q, %v", got, err)
	}
}

func TestSearchResponseCases(t *testing.T) {
	cases := []struct {
		name, body, want string
		bad              bool
	}{
		{"empty", `{"results":[]}`, "No search results found.", false},
		{"missing highlights", `{"results":[{"url":"https://example.com","description":"summary"}]}`, "Highlights unavailable. summary", false},
		{"null highlights", `{"results":[{"url":"https://example.com","highlights":null}]}`, "Highlights unavailable.", false},
		{"failed highlights", `{"results":[{"url":"https://example.com","highlights":{"code":"TIMEOUT","message":"private-provider-error"}}]}`, "Highlights unavailable.", false},
		{"future highlights", `{"results":[{"url":"https://example.com","highlights":{"code":"FUTURE_STATUS"}}]}`, "Highlights unavailable.", false},
		{"empty highlights", `{"results":[{"url":"https://example.com","highlights":{"code":"SUCCESS","highlights":[]}}]}`, "Highlights unavailable.", false},
		{"valid IPv6 port", `{"results":[{"url":"https://[::1]:443/path"}]}`, "https://[::1]:443/path", false},
		{"explicit false", `{"partial":false,"results":[]}`, "No search results found.", false},
		{"missing results", `{}`, "", true},
		{"null results", `{"results":null}`, "", true},
		{"object results", `{"results":{}}`, "", true},
		{"scalar result", `{"results":[1]}`, "", true},
		{"partial", `{"partial":true,"results":[]}`, "", true},
		{"null partial", `{"partial":null,"results":[]}`, "", true},
		{"string partial", `{"partial":"false","results":[]}`, "", true},
		{"missing URL", `{"results":[{}]}`, "", true},
		{"javascript URL", `{"results":[{"url":"javascript:alert(1)"}]}`, "", true},
		{"missing host", `{"results":[{"url":"https://:443/path"}]}`, "", true},
		{"broken IPv6", `{"results":[{"url":"https://[broken]/path"}]}`, "", true},
		{"overflow port", `{"results":[{"url":"https://example.com:99999/path"}]}`, "", true},
		{"userinfo", `{"results":[{"url":"https://user:pass@example.com/path"}]}`, "", true},
		{"empty userinfo", `{"results":[{"url":"https://@example.com/path"}]}`, "", true},
		{"backslash", `{"results":[{"url":"https://example.com/a\\b"}]}`, "", true},
		{"control", `{"results":[{"url":"https://example.com/\nsecret"}]}`, "", true},
		{"missing success passages", `{"results":[{"url":"https://example.com","highlights":{"code":"SUCCESS"}}]}`, "", true},
		{"null success passages", `{"results":[{"url":"https://example.com","highlights":{"code":"SUCCESS","highlights":null}}]}`, "", true},
		{"object success passages", `{"results":[{"url":"https://example.com","highlights":{"code":"SUCCESS","highlights":{"0":"passage"}}}]}`, "", true},
		{"nonstring passage", `{"results":[{"url":"https://example.com","highlights":{"code":"SUCCESS","highlights":[1]}}]}`, "", true},
		{"nonstring status", `{"results":[{"url":"https://example.com","highlights":{"code":1}}]}`, "", true},
		{"scalar highlights", `{"results":[{"url":"https://example.com","highlights":"bad"}]}`, "", true},
		{"invalid JSON", `private-provider-error fixture-secret`, "", true},
		{"trailing JSON", `{"results":[]} {"private":"fixture-secret"}`, "", true},
		{"oversize", strings.Repeat("x", 2*1024*1024+1), "", true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			client := fixtureClient(t, func(w http.ResponseWriter, r *http.Request) { fmt.Fprint(w, tc.body) })
			got, err := client.Search("public query")
			if tc.bad {
				if err == nil || got != "" {
					t.Fatalf("invalid response accepted: %q, %v", got, err)
				}
			} else if err != nil || !strings.Contains(got, tc.want) {
				t.Fatalf("valid response rejected: %q, %v", got, err)
			}
			if strings.Contains(got+fmt.Sprintf("%+v", err), "fixture-secret") || strings.Contains(got+fmt.Sprintf("%+v", err), "private-provider-error") {
				t.Fatal("upstream payload or credential exposed")
			}
		})
	}
}

func TestRejectsInputBeforeNetwork(t *testing.T) {
	requests := 0
	client := fixtureClient(t, func(w http.ResponseWriter, r *http.Request) { requests++; fmt.Fprint(w, `{"results":[]}`) })
	for _, query := range []string{"", " \n ", strings.Repeat("界", 501), string([]byte{0xff})} {
		if _, err := client.Search(query); err == nil {
			t.Fatal("invalid query accepted")
		}
	}
	client.ApiKey.Value = "fixture-secret\nprivate-provider-error"
	if _, err := client.Search("public query"); err == nil || strings.Contains(fmt.Sprint(err), "fixture-secret") {
		t.Fatal("invalid credential accepted or exposed")
	}
	if requests != 0 {
		t.Fatal("invalid input reached network")
	}
	client.ApiKey.Value = "fixture-secret"
	if _, err := client.Search(strings.Repeat("界", 500)); err != nil {
		t.Fatal("valid Unicode query rejected")
	}
}

func TestSearchBoundsReturnedResults(t *testing.T) {
	client := fixtureClient(t, func(w http.ResponseWriter, r *http.Request) {
		items := make([]string, 6)
		for i := range items {
			items[i] = fmt.Sprintf(`{"url":"https://example.com/%d","title":"result-%d"}`, i, i)
		}
		fmt.Fprint(w, `{"results":[`+strings.Join(items, ",")+`]}`)
	})
	got, err := client.Search("public query")
	if err != nil || !strings.Contains(got, "result-4") || strings.Contains(got, "result-5") {
		t.Fatalf("native result budget not preserved: %q, %v", got, err)
	}
}

func TestTransportErrorDoesNotExposeURL(t *testing.T) {
	client := fixtureClient(t, func(w http.ResponseWriter, r *http.Request) { fmt.Fprint(w, `{"results":[]}`) })
	searchURL = "http://127.0.0.1:1/?private=fixture-secret"
	got, err := client.Search("public query")
	if err == nil || got != "" || strings.Contains(fmt.Sprintf("%+v", err), "fixture-secret") || strings.Contains(err.Error(), "127.0.0.1") {
		t.Fatal("transport exception exposed private request details")
	}
}

func TestHTTPFailuresAndRedirectsAreSafe(t *testing.T) {
	for _, status := range []int{301, 400, 401, 402, 403, 429, 500} {
		t.Run(fmt.Sprint(status), func(t *testing.T) {
			requests := 0
			client := fixtureClient(t, func(w http.ResponseWriter, r *http.Request) {
				requests++
				w.Header().Set("Location", searchURL+"/redirect")
				w.WriteHeader(status)
				fmt.Fprint(w, `{"error":"private-provider-error fixture-secret \\u0066ixture-secret"}`)
			})
			got, err := client.Search("public query")
			if err == nil || got != "" || !strings.Contains(err.Error(), fmt.Sprint(status)) || requests != 1 {
				t.Fatalf("HTTP failure or redirect handled incorrectly: %q, %v, %d", got, err, requests)
			}
			if strings.Contains(fmt.Sprintf("%+v", err), "fixture-secret") || strings.Contains(err.Error(), "private-provider-error") {
				t.Fatal("provider failure leaked payload")
			}
		})
	}
}

func TestDeadlineClosesStalledResponse(t *testing.T) {
	for _, bodyStarted := range []bool{false, true} {
		t.Run(fmt.Sprint(bodyStarted), func(t *testing.T) {
			closed := make(chan struct{})
			client := fixtureClient(t, func(w http.ResponseWriter, r *http.Request) {
				_, _ = io.Copy(io.Discard, r.Body)
				if bodyStarted {
					w.WriteHeader(200)
					fmt.Fprint(w, `{"results":[`)
					w.(http.Flusher).Flush()
				}
				<-r.Context().Done()
				close(closed)
			})
			copyClient := *httpClient
			copyClient.Timeout = 40 * time.Millisecond
			httpClient = &copyClient
			started := time.Now()
			if _, err := client.Search("public query"); err == nil {
				t.Fatal("stalled response accepted")
			}
			if time.Since(started) > time.Second {
				t.Fatal("whole-request deadline not enforced")
			}
			select {
			case <-closed:
			case <-time.After(time.Second):
				t.Fatal("timed-out socket not closed")
			}
		})
	}
}
