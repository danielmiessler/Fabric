package openai

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"regexp"
	"strings"

	"github.com/danielmiessler/fabric/internal/i18n"

	"github.com/openai/openai-go/v3/shared"
)

// openAIModelPagesURL is where OpenAI publishes one Markdown page per model.
// The models endpoint has no reasoning fields, but each page lists its efforts.
// It is a variable so that tests can use a local server.
var openAIModelPagesURL = "https://developers.openai.com/api/docs/models"

// openAIDocsTransport is nil in production. Tests set it to trust a local TLS server.
var openAIDocsTransport http.RoundTripper

const (
	// maxOpenAIDocRedirects bounds the redirects that one public page can take.
	maxOpenAIDocRedirects    = 3
	maxOpenAIModelPageLength = 1024 * 1024
)

var (
	// A fine-tuned model name has a colon and can contain a private name. Fabric does not send such a name.
	openAIPublicModelName = regexp.MustCompile(`^[a-z0-9][a-z0-9.-]*$`)
	openAISnapshotDate    = regexp.MustCompile(`-\d{4}-\d{2}-\d{2}$`)
	// openAIListedSnapshot finds the list items of the Snapshots section.
	openAIListedSnapshot = regexp.MustCompile("(?m)^- `([a-z0-9.-]+-\\d{4}-\\d{2}-\\d{2})`")
	openAIEffortList     = regexp.MustCompile("(?i)reasoning\\.effort`?\\s+supports:?\\s+([^.]+)\\.")
	openAIEffortListSep  = regexp.MustCompile(`\s*,\s*and\s+|\s*,\s*|\s+and\s+`)
	openAINoneRejected   = regexp.MustCompile("(?i)rejects\\s+requests\\s+that\\s+set\\s+reasoning\\s+effort\\s+to\\s+`none`")
)

// openAIPageFor returns the page of a model. found is false when Fabric must not ask OpenAI:
// the base URL is not an OpenAI endpoint, or the model name is not a public name.
func openAIPageFor(baseURL, model string) (pageURL, name string, found bool) {
	// The regional hosts, for example eu.api.openai.com, are OpenAI endpoints too.
	base, err := url.Parse(baseURL)
	if err != nil || !strings.HasSuffix("."+strings.ToLower(base.Hostname()), ".api.openai.com") ||
		!openAIPublicModelName.MatchString(model) {
		return "", "", false
	}
	name = openAISnapshotDate.ReplaceAllString(model, "")
	return openAIModelPagesURL + "/" + name + ".md", name, true
}

// fetchOpenAIPageReasoning reads the page of a model. The page also covers its dated snapshots.
func fetchOpenAIPageReasoning(ctx context.Context, pageURL, name string) (map[string]reasoningOff, error) {
	page, err := fetchOpenAIModelPage(ctx, pageURL)
	if err != nil {
		return nil, err
	}
	capability := parseOpenAIModelPage(page)
	ret := map[string]reasoningOff{name: capability}
	for _, match := range openAIListedSnapshot.FindAllStringSubmatch(page, -1) {
		ret[match[1]] = capability
	}
	return ret, nil
}

// fetchOpenAIModelPage sends no API key. Only the public page is requested.
func fetchOpenAIModelPage(ctx context.Context, pageURL string) (string, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, pageURL, nil)
	if err != nil {
		return "", err
	}
	client := &http.Client{Transport: openAIDocsTransport, CheckRedirect: openAIDocsRedirect}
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

// openAIDocsRedirect follows a public page redirect only to the same HTTPS origin, and at most
// maxOpenAIDocRedirects times. The models request keeps refuseRedirect, because it has a key.
func openAIDocsRedirect(req *http.Request, via []*http.Request) error {
	if len(via) > maxOpenAIDocRedirects {
		return errors.New(i18n.T("openai_docs_too_many_redirects"))
	}
	if req.URL.Scheme != "https" || req.URL.Host != via[0].URL.Host {
		return errors.New(i18n.T("openai_docs_redirect_refused"))
	}
	return nil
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
