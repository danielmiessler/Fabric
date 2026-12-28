package openai

import (
	"cmp"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"os"
	"slices"
	"strings"
	"time"

	"github.com/danielmiessler/fabric/internal/domain"
	"github.com/danielmiessler/fabric/internal/i18n"
	debuglog "github.com/danielmiessler/fabric/internal/log"
	openai "github.com/openai/openai-go/v3"
	"github.com/openai/openai-go/v3/option"
	"github.com/openai/openai-go/v3/shared"
)

// ReasoningOffSource tells how a client learns whether a model accepts --thinking=off.
// A client has exactly one source.
type ReasoningOffSource int

const (
	// ReasoningOffNoSource: Fabric does not ask. --thinking=off warns and sends nothing.
	ReasoningOffNoSource ReasoningOffSource = iota
	// ReasoningOffAllModels: the provider documents "none" for every model (Dory2-Metal).
	ReasoningOffAllModels
	// ReasoningOffModelList: each model in the model list has a "reasoning" object (OpenRouter).
	ReasoningOffModelList
	// ReasoningOffOpenAIPages: OpenAI's public model pages. Used only for api.openai.com.
	ReasoningOffOpenAIPages
)

// reasoningOff is the setting that turns reasoning off for one model.
type reasoningOff string

const (
	reasoningOffUnknown     reasoningOff = ""
	reasoningOffEffortNone  reasoningOff = "effort_none"   // send the effort "none"
	reasoningOffDisabled    reasoningOff = "enabled_false" // send reasoning.enabled=false
	reasoningOffUnsupported reasoningOff = "unsupported"   // reasoning is mandatory
)

const (
	// reasoningRetryDelay is the wait after a failed discovery before the next try.
	reasoningRetryDelay     = time.Hour
	reasoningRequestTimeout = 10 * time.Second
)

// SetReasoningOffSource sets how the client learns the reasoning capability of its models.
func (o *Client) SetReasoningOffSource(source ReasoningOffSource) {
	o.reasoningSource = source
}

// reasoningSourceFor is the one place that maps the source to a cache key and a fetch function.
// found is false when the source does not apply to the model.
func (o *Client) reasoningSourceFor(model string) (key string, fetch func(context.Context) (map[string]reasoningOff, error), found bool) {
	switch o.reasoningSource {
	case ReasoningOffModelList:
		return o.metadataCacheKey(), o.fetchModelListReasoning, true
	case ReasoningOffOpenAIPages:
		pageURL, name, ok := openAIPageFor(o.baseURL(), model)
		if !ok {
			return "", nil, false
		}
		return pageURL, func(ctx context.Context) (map[string]reasoningOff, error) {
			return fetchOpenAIPageReasoning(ctx, pageURL, name)
		}, true
	}
	return "", nil, false
}

// reasoningFetch asks the provider for the reasoning capability of each model it lists.
type reasoningFetch = func(context.Context) (map[string]reasoningOff, error)

// prepareReasoning finds the capability of the model before a request with --thinking=off.
// Send and SendStream call it with the caller's context, before they build the request.
// It returns only ctx.Err(), and then it does no I/O and stores nothing.
func (o *Client) prepareReasoning(ctx context.Context, opts *domain.ChatOptions) error {
	if !isThinkingOff(opts.Thinking) {
		return nil
	}
	key, fetch, found := o.reasoningSourceFor(opts.Model)
	if !found {
		return nil
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	if _, fresh := o.freshReasoning(key); fresh {
		return nil
	}
	// singleflight runs one discovery per key. The fetch uses its own timeout, not this caller's
	// context, so a caller that gives up does not fail the discovery for the others.
	result := o.reasoningCalls.DoChan(key, func() (any, error) {
		// Recheck inside the shared call. A caller that just missed the cache may find a fresh entry.
		if _, fresh := o.freshReasoning(key); fresh {
			return nil, nil
		}
		fetchCtx, cancel := context.WithTimeout(context.Background(), reasoningRequestTimeout)
		defer cancel()
		models, err := fetch(fetchCtx)
		if err != nil {
			debuglog.Debug(debuglog.Basic, "Reasoning discovery failed for %s: %v\n", o.GetName(), err)
			o.storeReasoning(key, nil, true)
		} else {
			o.storeReasoning(key, models, false)
		}
		return nil, nil
	})
	select {
	case <-result:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}

// reasoningParams is the API-neutral reasoning request. Each builder writes it in its own shape.
type reasoningParams struct {
	effort   shared.ReasoningEffort // empty: send no effort
	disabled bool                   // send reasoning.enabled=false
}

// resolveReasoning turns --thinking into the reasoning request for opts.Model. It is the only
// place that maps a level to a setting. For an explicit off, it reads the caches and makes no
// request. It warns on stderr when the model cannot turn reasoning off, or when Fabric cannot verify it.
func (o *Client) resolveReasoning(opts *domain.ChatOptions) (p reasoningParams) {
	if !isThinkingOff(opts.Thinking) {
		switch domain.ThinkingLevel(strings.ToLower(string(opts.Thinking))) {
		case domain.ThinkingLow:
			p.effort = shared.ReasoningEffortLow
		case domain.ThinkingMedium:
			p.effort = shared.ReasoningEffortMedium
		case domain.ThinkingHigh:
			p.effort = shared.ReasoningEffortHigh
		}
		return
	}
	switch o.cachedReasoningOff(opts.Model) {
	case reasoningOffEffortNone:
		p.effort = shared.ReasoningEffortNone
	case reasoningOffDisabled:
		p.disabled = true
	case reasoningOffUnsupported:
		// The TUI sets Quiet. A warning on the screen would overwrite the TUI.
		if !opts.Quiet {
			fmt.Fprintf(os.Stderr, i18n.T("openai_warning_reasoning_mandatory"), opts.Model)
		}
	case reasoningOffUnknown:
		if !opts.Quiet {
			fmt.Fprintf(os.Stderr, i18n.T("openai_warning_reasoning_off_unknown"), opts.Model, o.GetName())
		}
	}
	return
}

func (o *Client) cachedReasoningOff(model string) reasoningOff {
	if o.reasoningSource == ReasoningOffAllModels {
		return reasoningOffEffortNone
	}
	key, _, found := o.reasoningSourceFor(model)
	if !found {
		return reasoningOffUnknown
	}
	entry, fresh := o.freshReasoning(key)
	if !fresh {
		return reasoningOffUnknown
	}
	return entry.Reasoning[model]
}

// freshReasoning returns the newer of the memory entry and the disk entry. Another client
// with the same account and endpoint can write the disk, so a long-running client sees a refresh.
// Without a disk, the memory entry is used.
func (o *Client) freshReasoning(key string) (modelsCacheEntry, bool) {
	o.reasoningMu.Lock()
	entry, found := o.reasoningEntries[key]
	o.reasoningMu.Unlock()
	if disk, ok := readCacheEntry(o.GetName(), key, 0); ok && (!found || disk.FetchedAt.After(entry.FetchedAt)) {
		entry, found = disk, true
	}
	return entry, found && entry.reasoningFresh()
}

// storeReasoning updates memory and the disk. It holds the lock only for the map, never for I/O.
func (o *Client) storeReasoning(key string, models map[string]reasoningOff, failed bool) {
	entry := modelsCacheEntry{URL: key, FetchedAt: time.Now(), Reasoning: models, ReasoningFailed: failed}
	o.reasoningMu.Lock()
	if o.reasoningEntries == nil {
		o.reasoningEntries = map[string]modelsCacheEntry{}
	}
	o.reasoningEntries[key] = entry
	o.reasoningMu.Unlock()
	if err := writeCacheEntry(o.GetName(), entry); err != nil {
		debuglog.Debug(debuglog.Basic, "Cannot write the reasoning cache for %s: %v\n", o.GetName(), err)
	}
}

func (e modelsCacheEntry) reasoningFresh() bool {
	if e.ReasoningFailed {
		return time.Since(e.FetchedAt) <= reasoningRetryDelay
	}
	return time.Since(e.FetchedAt) <= modelsCacheTTL
}

// recordReasoningMetadata keeps the capabilities from a model list that ListModels already has.
func (o *Client) recordReasoningMetadata(models []openai.Model) {
	if o.reasoningSource != ReasoningOffModelList || len(models) == 0 {
		return
	}
	o.storeReasoning(o.metadataCacheKey(), parseReasoningMetadata(models), false)
}

func (o *Client) fetchModelListReasoning(ctx context.Context) (map[string]reasoningOff, error) {
	if o.ApiClient == nil {
		return nil, fmt.Errorf(i18n.T("vendor_not_configured"), o.GetName())
	}
	page, err := o.ApiClient.Models.List(ctx, option.WithMaxRetries(0))
	if err != nil {
		return nil, err
	}
	return parseReasoningMetadata(page.Data), nil
}

func isThinkingOff(level domain.ThinkingLevel) bool {
	return strings.EqualFold(string(level), string(domain.ThinkingOff))
}

func (o *Client) baseURL() string {
	// With no base URL, the SDK reads OPENAI_BASE_URL from the environment.
	return cmp.Or(o.ApiBaseURL.Value, os.Getenv("OPENAI_BASE_URL"))
}

// metadataCacheKey includes a hash of the API key, because a provider can
// show different models to different accounts.
func (o *Client) metadataCacheKey() string {
	sum := sha256.Sum256([]byte(o.ApiKey.Value))
	return o.baseURL() + "#" + hex.EncodeToString(sum[:])[:12]
}

// parseReasoningMetadata reads the "reasoning" object of each model.
// See https://openrouter.ai/docs/guides/best-practices/reasoning-tokens
func parseReasoningMetadata(models []openai.Model) map[string]reasoningOff {
	ret := map[string]reasoningOff{}
	for _, model := range models {
		var meta struct {
			Mandatory        *bool           `json:"mandatory"`
			SupportedEfforts json.RawMessage `json:"supported_efforts"`
		}
		raw := model.JSON.ExtraFields["reasoning"].Raw()
		if json.Unmarshal([]byte(raw), &meta) != nil || meta.Mandatory == nil {
			continue
		}
		if *meta.Mandatory {
			ret[model.ID] = reasoningOffUnsupported
			continue
		}
		// With no list, the model has no effort selection. An explicit null accepts
		// all efforts. RawMessage keeps the difference.
		if meta.SupportedEfforts == nil {
			ret[model.ID] = reasoningOffDisabled
			continue
		}
		var efforts []string
		if json.Unmarshal(meta.SupportedEfforts, &efforts) != nil {
			continue
		}
		if efforts == nil || slices.Contains(efforts, string(shared.ReasoningEffortNone)) {
			ret[model.ID] = reasoningOffEffortNone
		} else {
			ret[model.ID] = reasoningOffDisabled
		}
	}
	return ret
}
