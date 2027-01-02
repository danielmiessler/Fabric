package cli

import (
	"io"
	"net/http"
	"os"
	"path/filepath"
	"sync/atomic"
	"testing"

	"github.com/danielmiessler/fabric/internal/core"
	"github.com/danielmiessler/fabric/internal/plugins"
	"github.com/danielmiessler/fabric/internal/plugins/db/fsdb"
	"github.com/danielmiessler/fabric/internal/tools/exa"
	"github.com/danielmiessler/fabric/internal/tools/firecrawl"
	"github.com/danielmiessler/fabric/internal/tools/olostep"
	"github.com/danielmiessler/fabric/internal/tools/parallel"
	"github.com/danielmiessler/fabric/internal/tools/perplexitysearch"
	"github.com/danielmiessler/fabric/internal/tools/serply"
	"github.com/danielmiessler/fabric/internal/tools/tinyfish"
	"github.com/jessevdk/go-flags"
	"github.com/stretchr/testify/require"
)

func TestSearchToolPrecedenceAndOptIn(t *testing.T) {
	registry := &core.PluginRegistry{Parallel: parallel.NewClient(), Serply: serply.NewClient(), Firecrawl: firecrawl.NewClient()}

	// Explicit provider errors take precedence: Serply and Firecrawl configured checks run first.
	for _, flags := range []*Flags{{SerplySearch: "query", ParallelSearch: "query"}, {FirecrawlSearch: "query", ParallelSearch: "query"}} {
		_, _, err := handleToolProcessing(flags, registry)
		require.ErrorContains(t, err, "not configured")
	}

	// No opt-in (no ParallelSearch flag) makes no search requests.
	for _, flags := range []*Flags{{}, {Search: true}, {DryRun: true}} {
		_, handled, err := handleToolProcessing(flags, registry)
		require.NoError(t, err)
		require.False(t, handled)
	}
}

func TestSearchOnlyRunStartsWithoutEnvFile(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("USERPROFILE", home)

	_, err := initializeFabric((&Flags{}).isSearchOnly())
	require.ErrorContains(t, err, ".env")

	require.False(t, (&Flags{KeenableSearch: "query", Pattern: "summarize"}).isSearchOnly())
	registry, err := initializeFabric((&Flags{KeenableSearch: "query"}).isSearchOnly())
	require.NoError(t, err)
	require.NotNil(t, registry)
	require.NoFileExists(t, filepath.Join(home, ".config", "fabric", ".env"))
}

func TestTinyFishSearchRequiresApiKey(t *testing.T) {
	registry := &core.PluginRegistry{TinyFish: tinyfish.NewClient()}

	_, _, err := handleToolProcessing(&Flags{TinyFishSearch: "query"}, registry)
	require.ErrorContains(t, err, "TinyFish is not configured")
	require.True(t, (&Flags{TinyFishSearch: "query"}).isSearchOnly())
}

func TestExaAndOlostepSearchRequireApiKey(t *testing.T) {
	registry := &core.PluginRegistry{Exa: exa.NewClient(), Olostep: olostep.NewClient()}
	for name, flags := range map[string]*Flags{"Exa": {ExaSearch: "query"}, "Olostep": {OlostepSearch: "query"}} {
		_, _, err := handleToolProcessing(flags, registry)
		require.ErrorContains(t, err, name+" is not configured")
		require.True(t, flags.isSearchOnly())
	}
}

func TestPerplexitySearchRequiresApiKey(t *testing.T) {
	registry := &core.PluginRegistry{Perplexity: perplexitysearch.NewClient()}

	_, _, err := handleToolProcessing(&Flags{PerplexitySearch: "query"}, registry)
	require.ErrorContains(t, err, "Perplexity Search is not configured")
}

func TestPerplexitySearchDispatch(t *testing.T) {
	const results = "## Title\nhttps://example.com\n\nText"
	for _, tc := range []struct {
		name          string
		pattern, fail bool
	}{
		{"standalone", false, false},
		{"chat", true, false},
		{"unauthorized", false, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Setenv("HOME", t.TempDir())
			oldArgs, oldStdin := os.Args, os.Stdin
			t.Cleanup(func() { os.Args, os.Stdin = oldArgs, oldStdin })
			input, err := os.Open(os.DevNull)
			require.NoError(t, err)
			defer input.Close()
			os.Stdin = input
			os.Args = []string{"fabric", "--perplexity_search", "private query"}
			if tc.pattern {
				os.Args = append(os.Args, "-p", "summarize")
			}
			flags, err := Init()
			require.NoError(t, err)
			require.Equal(t, "private query", flags.PerplexitySearch)
			require.Equal(t, !tc.pattern, flags.isSearchOnly())
			stubHTTPDefaultTransport(t, func(w http.ResponseWriter, r *http.Request) {
				if tc.fail {
					w.WriteHeader(http.StatusUnauthorized)
					_, _ = io.WriteString(w, r.Header.Get("Authorization")+" private query")
					return
				}
				_, _ = io.WriteString(w, `{"results":[{"title":"Title","url":"https://example.com","snippet":"Text"}]}`)
			})
			registry := &core.PluginRegistry{Perplexity: perplexitysearch.NewClient()}
			registry.Perplexity.ApiKey.Value = "fake-key"
			var message string
			var handled bool
			out := captureStdout(t, func() { message, handled, err = handleToolProcessing(flags, registry) })
			require.Equal(t, !tc.pattern && !tc.fail, handled)
			if tc.fail {
				require.EqualError(t, err, "API request failed: status 401")
				require.Empty(t, message)
				require.Empty(t, out)
				return
			}
			require.NoError(t, err)
			require.Equal(t, results, message)
			if tc.pattern {
				require.Empty(t, out)
			} else {
				require.Equal(t, results+"\n", string(out))
			}
		})
	}
}

func TestBlankSearchQuery(t *testing.T) {
	flags := &Flags{PerplexitySearch: " \t\n "}
	require.False(t, flags.isSearchOnly())
	message, handled, err := handleToolProcessing(flags, &core.PluginRegistry{})
	require.NoError(t, err)
	require.False(t, handled)
	require.Empty(t, message)
}

func TestSearchProviderRouting(t *testing.T) {
	t.Setenv("HOME", t.TempDir())
	r, err := core.NewPluginRegistry(fsdb.NewDb(t.TempDir()))
	require.NoError(t, err)
	for _, tc := range []struct {
		option, host string
		key          *plugins.SetupQuestion
	}{
		{"serply", "api.serply.io", r.Serply.ApiKey},
		{"firecrawl", "api.firecrawl.dev", r.Firecrawl.ApiKey},
		{"parallel", "mcp.parallel.ai", r.Parallel.ApiKey},
		{"searchapi", "www.searchapi.io", r.SearchApi.ApiKey},
		{"serpapi", "serpapi.com", r.SerpApi.ApiKey},
		{"sofya", "sofya.co", r.Sofya.ApiKey},
		{"specstream", "api.specstream.ai", r.SpecStream.ApiKey},
		{"contextdev", "api.context.dev", r.ContextDev.ApiKey},
		{"tinyfish", "api.search.tinyfish.ai", r.TinyFish.ApiKey},
		{"perplexity", "api.perplexity.ai", r.Perplexity.ApiKey},
		{"exa", "api.exa.ai", r.Exa.ApiKey},
		{"olostep", "api.olostep.com", r.Olostep.ApiKey},
		{"keenable", "api.keenable.ai", r.Keenable.ApiKey},
	} {
		t.Run(tc.option, func(t *testing.T) {
			tc.key.Value = "test-key"
			var f Flags
			_, err := flags.NewParser(&f, flags.None).ParseArgs([]string{"--" + tc.option + "_search", "two words"})
			require.NoError(t, err)
			require.True(t, f.isSearchOnly())
			var called atomic.Bool
			stubHTTPDefaultTransport(t, func(w http.ResponseWriter, req *http.Request) {
				if req.Host != tc.host {
					t.Errorf("got host %s, want %s", req.Host, tc.host)
				}
				called.Store(true)
				w.WriteHeader(http.StatusUnauthorized)
			})
			_, _, err = handleToolProcessing(&f, r)
			require.Error(t, err)
			require.True(t, called.Load())
		})
	}
}
