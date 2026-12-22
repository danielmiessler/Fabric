package cli

import (
	"path/filepath"
	"testing"

	"github.com/danielmiessler/fabric/internal/core"
	"github.com/danielmiessler/fabric/internal/tools/firecrawl"
	"github.com/danielmiessler/fabric/internal/tools/parallel"
	"github.com/danielmiessler/fabric/internal/tools/perplexitysearch"
	"github.com/danielmiessler/fabric/internal/tools/serply"
	"github.com/danielmiessler/fabric/internal/tools/tinyfish"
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

func TestPerplexitySearchRequiresApiKey(t *testing.T) {
	registry := &core.PluginRegistry{Perplexity: perplexitysearch.NewClient()}

	_, _, err := handleToolProcessing(&Flags{PerplexitySearch: "query"}, registry)
	require.ErrorContains(t, err, "Perplexity Search is not configured")
	require.True(t, (&Flags{PerplexitySearch: "query"}).isSearchOnly())
	require.False(t, (&Flags{PerplexitySearch: "query", Pattern: "summarize"}).isSearchOnly())
}
