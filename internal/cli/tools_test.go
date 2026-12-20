package cli

import (
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/danielmiessler/fabric/internal/core"
	"github.com/danielmiessler/fabric/internal/tools/exa"
	"github.com/danielmiessler/fabric/internal/tools/firecrawl"
	"github.com/danielmiessler/fabric/internal/tools/parallel"
	"github.com/danielmiessler/fabric/internal/tools/serply"
	"github.com/danielmiessler/fabric/internal/tools/tinyfish"
	"github.com/stretchr/testify/require"
)

func TestSearchToolPrecedenceAndOptIn(t *testing.T) {
	registry := &core.PluginRegistry{Parallel: parallel.NewClient(), Serply: serply.NewClient(), Firecrawl: firecrawl.NewClient()}

	// Explicit provider errors take precedence: Serply and Firecrawl configured checks run first.
	for _, flags := range []*Flags{{SerplySearch: "query", ParallelSearch: "query"}, {FirecrawlSearch: "query", ParallelSearch: "query"}} {
		_, err := handleToolProcessing(flags, registry)
		require.ErrorContains(t, err, "not configured")
	}

	// No opt-in (no ParallelSearch flag) makes no search requests.
	for _, flags := range []*Flags{{}, {Search: true}, {DryRun: true}} {
		_, err := handleToolProcessing(flags, registry)
		require.NoError(t, err)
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

	_, err := handleToolProcessing(&Flags{TinyFishSearch: "query"}, registry)
	require.ErrorContains(t, err, "TinyFish is not configured")
	require.True(t, (&Flags{TinyFishSearch: "query"}).isSearchOnly())
}

func TestExaSearchRequiresApiKey(t *testing.T) {
	registry := &core.PluginRegistry{Exa: exa.NewClient()}

	_, err := handleToolProcessing(&Flags{ExaSearch: "query"}, registry)
	require.ErrorContains(t, err, "Exa is not configured")
	require.True(t, (&Flags{ExaSearch: "query"}).isSearchOnly())
}

type emptyExaTransport struct{ called bool }

func (tr *emptyExaTransport) RoundTrip(*http.Request) (*http.Response, error) {
	tr.called = true
	return &http.Response{
		StatusCode: http.StatusOK,
		Body:       io.NopCloser(strings.NewReader(`{"results":[]}`)),
	}, nil
}

func TestEmptyExaSearchDoesNotRequireModel(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("USERPROFILE", home)
	t.Setenv("EXA_API_KEY", "test")

	oldArgs, oldTransport := os.Args, http.DefaultTransport
	t.Cleanup(func() { os.Args, http.DefaultTransport = oldArgs, oldTransport })
	os.Args = []string{"fabric", "--exa_search", "query"}
	transport := &emptyExaTransport{}
	http.DefaultTransport = transport

	require.NoError(t, Cli("test"))
	require.True(t, transport.called)
}
