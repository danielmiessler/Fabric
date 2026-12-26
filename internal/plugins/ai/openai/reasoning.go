package openai

import (
	"cmp"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"regexp"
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

// reasoningOff tells how a model accepts a request to turn reasoning off.
type reasoningOff string

const (
	reasoningOffUnknown     reasoningOff = ""
	reasoningOffEffortNone  reasoningOff = "effort_none"   // send the effort "none"
	reasoningOffDisabled    reasoningOff = "enabled_false" // send reasoning.enabled=false
	reasoningOffUnsupported reasoningOff = "unsupported"   // reasoning is mandatory
)

const (
	// reasoningRetryDelay is the time between two tries after a failed discovery.
	reasoningRetryDelay      = time.Hour
	reasoningRequestTimeout  = 10 * time.Second
	maxOpenAIModelPageLength = 1024 * 1024
)

// EnableEffortNone lets --thinking=off send the reasoning effort "none" for
// all models of the provider. Use it only if the provider documents "none"
// for its full API.
func (o *Client) EnableEffortNone() {
	o.findReasoningOff = func(string) reasoningOff { return reasoningOffEffortNone }
}

// EnableReasoningMetadata reads the reasoning capabilities from the models
// endpoint of the provider. Use it only if the provider documents the
// "reasoning" object of OpenRouter.
func (o *Client) EnableReasoningMetadata() {
	o.reasoningMetadata = true
	o.findReasoningOff = o.metadataReasoningOff
}

// resolveReasoningOff finds the setting for an explicit --thinking=off.
// It writes a warning to stderr when the request cannot turn reasoning off.
func (o *Client) resolveReasoningOff(opts *domain.ChatOptions) (ret reasoningOff) {
	if !strings.EqualFold(string(opts.Thinking), string(domain.ThinkingOff)) {
		return reasoningOffUnknown
	}
	if o.findReasoningOff != nil {
		ret = o.findReasoningOff(opts.Model)
	}
	switch ret {
	case reasoningOffUnsupported:
		fmt.Fprintf(os.Stderr, i18n.T("openai_warning_reasoning_mandatory"), opts.Model)
	case reasoningOffUnknown:
		fmt.Fprintf(os.Stderr, i18n.T("openai_warning_reasoning_off_unknown"), opts.Model, o.GetName())
	}
	return
}

// cachedReasoningOff reads the capability of a model from the memory or from
// the model cache. When the entry is expired, it calls fetch one time. It does
// not use an expired entry after a failed fetch, because Fabric cannot verify it.
func (o *Client) cachedReasoningOff(
	key, model string, fetch func(context.Context) (map[string]reasoningOff, error),
) reasoningOff {
	// The lock stays during the fetch, so parallel requests cause only one fetch.
	o.reasoningMu.Lock()
	defer o.reasoningMu.Unlock()

	entry, ok := o.reasoningEntries[key]
	if !ok || !entry.reasoningFresh() {
		entry, ok = readCacheEntry(o.GetName(), key, 0)
	}
	if !ok || !entry.reasoningFresh() {
		ctx, cancel := context.WithTimeout(context.Background(), reasoningRequestTimeout)
		defer cancel()
		models, err := fetch(ctx)
		if err != nil {
			debuglog.Debug(debuglog.Basic, "Reasoning discovery failed for %s: %v\n", o.GetName(), err)
		}
		entry = o.storeReasoning(key, models, err != nil)
	}
	return entry.Reasoning[model]
}

// storeReasoning must run with reasoningMu locked.
func (o *Client) storeReasoning(key string, models map[string]reasoningOff, failed bool) modelsCacheEntry {
	entry := modelsCacheEntry{URL: key, FetchedAt: time.Now(), Reasoning: models, ReasoningFailed: failed}
	if o.reasoningEntries == nil {
		o.reasoningEntries = map[string]modelsCacheEntry{}
	}
	o.reasoningEntries[key] = entry
	if err := writeCacheEntry(o.GetName(), entry); err != nil {
		debuglog.Debug(debuglog.Basic, "Cannot write the reasoning cache for %s: %v\n", o.GetName(), err)
	}
	return entry
}

func (e modelsCacheEntry) reasoningFresh() bool {
	if e.ReasoningFailed {
		return time.Since(e.FetchedAt) <= reasoningRetryDelay
	}
	return time.Since(e.FetchedAt) <= modelsCacheTTL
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

func (o *Client) metadataReasoningOff(model string) reasoningOff {
	if o.ApiClient == nil {
		return reasoningOffUnknown
	}
	return o.cachedReasoningOff(o.metadataCacheKey(), model, func(ctx context.Context) (map[string]reasoningOff, error) {
		page, err := o.ApiClient.Models.List(ctx, option.WithMaxRetries(0))
		if err != nil {
			return nil, err
		}
		return parseReasoningMetadata(page.Data), nil
	})
}

// recordReasoningMetadata keeps the capabilities from a model list that Fabric already has.
func (o *Client) recordReasoningMetadata(models []openai.Model) {
	if !o.reasoningMetadata || len(models) == 0 {
		return
	}
	o.reasoningMu.Lock()
	defer o.reasoningMu.Unlock()
	o.storeReasoning(o.metadataCacheKey(), parseReasoningMetadata(models), false)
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

// openAIModelPagesURL is the location of the OpenAI model pages. The OpenAI models
// endpoint has no reasoning metadata, but each page lists the efforts of its model.
// It is a variable so that tests can use a local server.
var openAIModelPagesURL = "https://developers.openai.com/api/docs/models"

var (
	// A fine-tuned model name has a colon and can have a private name in it.
	// Fabric does not send such a name to the documentation site.
	openAIPublicModelName = regexp.MustCompile(`^[a-z0-9][a-z0-9.-]*$`)
	openAISnapshotDate    = regexp.MustCompile(`-\d{4}-\d{2}-\d{2}$`)

	// openAIListedSnapshot finds the list items of the Snapshots section.
	openAIListedSnapshot = regexp.MustCompile("(?m)^- `([a-z0-9.-]+-\\d{4}-\\d{2}-\\d{2})`")

	openAIEffortList    = regexp.MustCompile("(?i)reasoning\\.effort`?\\s+supports:?\\s+([^.]+)\\.")
	openAIEffortListSep = regexp.MustCompile(`\s*,\s*and\s+|\s*,\s*|\s+and\s+`)
	openAINoneRejected  = regexp.MustCompile("(?i)rejects\\s+requests\\s+that\\s+set\\s+reasoning\\s+effort\\s+to\\s+`none`")
)

func (o *Client) openAIReasoningOff(model string) reasoningOff {
	// The pages describe only the OpenAI endpoint, not a proxy with the same model names.
	// The regional hosts, for example eu.api.openai.com, are OpenAI endpoints too.
	base, err := url.Parse(o.baseURL())
	if err != nil || !strings.HasSuffix("."+strings.ToLower(base.Hostname()), ".api.openai.com") ||
		!openAIPublicModelName.MatchString(model) {
		return reasoningOffUnknown
	}
	name := openAISnapshotDate.ReplaceAllString(model, "")
	pageURL := openAIModelPagesURL + "/" + name + ".md"
	return o.cachedReasoningOff(pageURL, model, func(ctx context.Context) (map[string]reasoningOff, error) {
		page, err := fetchOpenAIModelPage(ctx, pageURL)
		if err != nil {
			return nil, err
		}
		capability := parseOpenAIModelPage(page)
		ret := map[string]reasoningOff{name: capability}
		// A snapshot has no page of its own. The page of the model lists it.
		for _, match := range openAIListedSnapshot.FindAllStringSubmatch(page, -1) {
			ret[match[1]] = capability
		}
		return ret, nil
	})
}

func fetchOpenAIModelPage(ctx context.Context, pageURL string) (string, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, pageURL, nil)
	if err != nil {
		return "", err
	}
	client := &http.Client{CheckRedirect: refuseRedirect}
	resp, err := client.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("%s: %s", pageURL, resp.Status)
	}
	body, err := io.ReadAll(io.LimitReader(resp.Body, maxOpenAIModelPageLength))
	return string(body), err
}

// parseOpenAIModelPage accepts only the two statements that OpenAI uses for the
// effort "none". For all other text, the result is unknown.
func parseOpenAIModelPage(page string) reasoningOff {
	if openAINoneRejected.MatchString(page) {
		return reasoningOffUnsupported
	}
	match := openAIEffortList.FindStringSubmatch(page)
	if match == nil {
		return reasoningOffUnknown
	}
	list := strings.NewReplacer("`", "", "(default)", "").Replace(match[1])
	ret := reasoningOffUnsupported
	for _, effort := range openAIEffortListSep.Split(strings.TrimSpace(list), -1) {
		switch shared.ReasoningEffort(strings.TrimSpace(effort)) {
		case shared.ReasoningEffortNone:
			ret = reasoningOffEffortNone
		case shared.ReasoningEffortMinimal, shared.ReasoningEffortLow, shared.ReasoningEffortMedium,
			shared.ReasoningEffortHigh, shared.ReasoningEffortXhigh, shared.ReasoningEffortMax:
		default:
			return reasoningOffUnknown
		}
	}
	return ret
}
