package bedrock

import (
	"bytes"
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"testing"

	"github.com/danielmiessler/fabric/internal/chat"
	"github.com/danielmiessler/fabric/internal/domain"
	"github.com/danielmiessler/fabric/internal/i18n"

	"github.com/aws/aws-sdk-go-v2/service/bedrockruntime/types"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestNewClient_CreatesAllSetupQuestions(t *testing.T) {
	client := NewClient()

	require.NotNil(t, client)
	require.NotNil(t, client.PluginBase)
	assert.Equal(t, "Bedrock", client.GetName())

	require.NotNil(t, client.bedrockRegion, "bedrockRegion setup question should exist")
	require.NotNil(t, client.bedrockAPIKey, "bedrockAPIKey setup question should exist")
	require.NotNil(t, client.bedrockAccessKey, "bedrockAccessKey setup question should exist")
	require.NotNil(t, client.bedrockSecretKey, "bedrockSecretKey setup question should exist")

	assert.True(t, client.bedrockRegion.Required, "region should be required")
	assert.False(t, client.bedrockAPIKey.Required, "API key should be optional")
	assert.False(t, client.bedrockAccessKey.Required, "access key should be optional")
	assert.False(t, client.bedrockSecretKey.Required, "secret key should be optional")
}

func TestNewClient_SetupQuestionOrder(t *testing.T) {
	client := NewClient()

	// The API key comes before the access keys because it is the simplest auth method.
	require.Len(t, client.SetupQuestions, 4)
	assert.Contains(t, client.SetupQuestions[0].EnvVariable, "AWS_REGION")
	assert.Contains(t, client.SetupQuestions[1].EnvVariable, "API_KEY")
	assert.Contains(t, client.SetupQuestions[2].EnvVariable, "AWS_ACCESS_KEY_ID")
	assert.Contains(t, client.SetupQuestions[3].EnvVariable, "AWS_SECRET_ACCESS_KEY")
}

func TestNewClient_DeferredInit(t *testing.T) {
	client := NewClient()

	assert.Nil(t, client.runtimeClient, "runtimeClient should be nil before configure()")
	assert.Nil(t, client.controlPlaneClient, "controlPlaneClient should be nil before configure()")
}

func TestConfigure_EmptyRegion_ReturnsError(t *testing.T) {
	client := NewClient()
	client.bedrockRegion.Value = ""

	err := client.configure()
	assert.Error(t, err, "configure() should return error when region is empty")
}

func TestConfigure_InvalidRegion_ReturnsError(t *testing.T) {
	client := NewClient()
	client.bedrockRegion.Value = "bad"

	err := client.configure()
	assert.Error(t, err, "configure() should return error for invalid region")
}

func TestConfigure_ValidRegion_BearerToken(t *testing.T) {
	t.Setenv("AWS_PROFILE", "")
	client := NewClient()
	client.bedrockRegion.Value = "us-east-1"
	client.bedrockAPIKey.Value = "test-absk-token"

	err := client.configure()
	assert.NoError(t, err, "configure() should succeed with valid region + API key")

	assert.NotNil(t, client.runtimeClient, "runtimeClient should be initialized")
	assert.NotNil(t, client.controlPlaneClient, "controlPlaneClient should be initialized")
}

func TestConfigure_ValidRegion_StaticCredentials(t *testing.T) {
	t.Setenv("AWS_PROFILE", "")
	client := NewClient()
	client.bedrockRegion.Value = "us-west-2"
	client.bedrockAccessKey.Value = "AKIAIOSFODNN7EXAMPLE"
	client.bedrockSecretKey.Value = "wJalrXUtnFEMI/K7MDENG/bPxRfiCYEXAMPLEKEY"

	err := client.configure()
	assert.NoError(t, err, "configure() should succeed with valid region + access key + secret key")

	assert.NotNil(t, client.runtimeClient, "runtimeClient should be initialized")
	assert.NotNil(t, client.controlPlaneClient, "controlPlaneClient should be initialized")
}

func TestConfigure_ValidRegion_DefaultChain(t *testing.T) {
	t.Setenv("AWS_PROFILE", "")
	client := NewClient()
	client.bedrockRegion.Value = "eu-west-1"

	err := client.configure()
	assert.NoError(t, err, "configure() should succeed with valid region and default credential chain")

	assert.NotNil(t, client.runtimeClient, "runtimeClient should be initialized")
	assert.NotNil(t, client.controlPlaneClient, "controlPlaneClient should be initialized")
}

func TestConfigure_BearerTokenPriority(t *testing.T) {
	t.Setenv("AWS_PROFILE", "")
	client := NewClient()
	client.bedrockRegion.Value = "us-east-1"
	client.bedrockAPIKey.Value = "test-absk-token"
	client.bedrockAccessKey.Value = "AKIAIOSFODNN7EXAMPLE"
	client.bedrockSecretKey.Value = "wJalrXUtnFEMI/K7MDENG/bPxRfiCYEXAMPLEKEY"

	err := client.configure()
	assert.NoError(t, err, "configure() should succeed when both auth methods are provided")

	// The test cannot see which credential provider the config uses. It only
	// checks that configure succeeded.
	assert.NotNil(t, client.runtimeClient)
}

func TestIsValidAWSRegion(t *testing.T) {
	tests := []struct {
		name     string
		region   string
		expected bool
	}{
		{"valid us-east-1", "us-east-1", true},
		{"valid eu-west-1", "eu-west-1", true},
		{"valid ap-southeast-2", "ap-southeast-2", true},
		{"too short", "us", false},
		{"too short 2", "bad", false},
		{"empty", "", false},
		{"just long enough", "us-ea", true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.Equal(t, tt.expected, isValidAWSRegion(tt.region))
		})
	}
}

func TestBearerTokenTransport_InjectsHeader(t *testing.T) {
	token := "test-absk-token-12345"

	var capturedReq *http.Request
	mockTransport := roundTripFunc(func(req *http.Request) (*http.Response, error) {
		capturedReq = req
		return &http.Response{StatusCode: 200}, nil
	})

	transport := &bearerTokenTransport{
		token:   token,
		wrapped: mockTransport,
	}

	req, _ := http.NewRequest("POST", "https://bedrock.us-east-1.amazonaws.com/model/invoke", nil)
	req.Header.Set("X-Original", "preserved")

	_, err := transport.RoundTrip(req)
	require.NoError(t, err)
	require.NotNil(t, capturedReq)

	assert.Equal(t, "Bearer "+token, capturedReq.Header.Get("Authorization"))

	assert.Empty(t, req.Header.Get("Authorization"), "original request should not be modified")

	assert.Equal(t, "preserved", capturedReq.Header.Get("X-Original"))
}

func TestBearerTokenTransport_StringRedactsToken(t *testing.T) {
	transport := &bearerTokenTransport{
		token:   "super-secret-absk-key",
		wrapped: http.DefaultTransport,
	}

	str := transport.String()
	assert.Contains(t, str, "REDACTED")
	assert.NotContains(t, str, "super-secret-absk-key", "token should not appear in String() output")
}

func TestDefaultBedrockModels_NotEmpty(t *testing.T) {
	assert.NotEmpty(t, defaultBedrockModels, "default models list should not be empty")
	for _, model := range defaultBedrockModels {
		assert.NotEmpty(t, model, "each model ID should be non-empty")
	}
}

func TestListModels_NilClient_WithApiKey_ReturnsFallback(t *testing.T) {
	client := NewClient()
	client.bedrockAPIKey.Value = "test-absk-token"

	models, err := client.ListModels(context.Background())
	assert.NoError(t, err, "ListModels should not error when falling back to static list")
	assert.Equal(t, defaultBedrockModels, models, "should return default models as fallback")
}

func TestListModels_NilClient_NoApiKey_ReturnsError(t *testing.T) {
	client := NewClient()

	_, err := client.ListModels(context.Background())
	assert.Error(t, err, "ListModels should error when client is nil and no API key for fallback")
}

func TestSendStream_NilClient_ReturnsError(t *testing.T) {
	client := NewClient()

	ch := make(chan domain.StreamUpdate, 10)
	opts := &domain.ChatOptions{Model: "test-model", Temperature: 0.7, TopP: 0.9}

	err := client.SendStream(context.Background(), nil, opts, ch)
	assert.Error(t, err, "SendStream should return error when client is nil")
	assert.Contains(t, err.Error(), i18n.T("bedrock_client_not_initialized"))
}

func TestSend_NilClient_ReturnsError(t *testing.T) {
	client := NewClient()

	opts := &domain.ChatOptions{Model: "test-model"}
	_, err := client.Send(context.Background(), nil, opts)
	assert.Error(t, err, "Send should return error when client is nil")
	assert.Contains(t, err.Error(), i18n.T("bedrock_client_not_initialized"))
}

func TestResponseTextFromContent_SkipsReasoning(t *testing.T) {
	content := []types.ContentBlock{
		&types.ContentBlockMemberReasoningContent{},
		&types.ContentBlockMemberText{Value: "summary"},
	}

	got, err := responseTextFromContent(content)

	require.NoError(t, err)
	assert.Equal(t, "summary", got)
}

func TestSetup_EnterKeepsSavedCredentials(t *testing.T) {
	tests := []struct {
		name    string
		answers string // auth method, Enter for each saved credential, region 1, model 1
		saved   map[string]string
	}{
		{"API key", "1\n\n1\n1\n", map[string]string{
			"BEDROCK_API_KEY": "ABSK-synthetic-key-1234",
		}},
		{"access key", "2\n\n\n1\n1\n", map[string]string{
			"BEDROCK_AWS_ACCESS_KEY_ID":     "AKIA-synthetic-id-1234",
			"BEDROCK_AWS_SECRET_ACCESS_KEY": "synthetic-secret-1234",
		}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Setenv("BEDROCK_AWS_REGION", "us-east-1")
			for name, value := range tt.saved {
				t.Setenv(name, value)
			}
			client := NewClient()
			require.NoError(t, client.Configure())

			input, answers, err := os.Pipe()
			require.NoError(t, err)
			_, err = answers.WriteString(tt.answers)
			require.NoError(t, err)
			require.NoError(t, answers.Close())
			stdin := os.Stdin
			os.Stdin = input
			defer func() { os.Stdin = stdin; _ = input.Close() }()
			withMockEndpointsURL("http://127.0.0.1:1", func() { err = client.Setup() })
			require.NoError(t, err)

			// Choosing a default model afterwards reads the settings from the environment again.
			require.NoError(t, client.Configure())
			var env bytes.Buffer
			client.SetupFillEnvFileContent(&env)
			for name, value := range tt.saved {
				assert.Contains(t, env.String(), name+"="+value+"\n")
			}
		})
	}
}

func TestSetupModelChoices_NotEmpty(t *testing.T) {
	assert.NotEmpty(t, setupModelChoices, "setup model choices should not be empty")

	hasUnprefixed := false
	hasUS := false
	hasEU := false
	hasAP := false
	for _, m := range setupModelChoices {
		if m == "anthropic.claude-sonnet-4-6" {
			hasUnprefixed = true
		}
		if m == "us.anthropic.claude-sonnet-4-6" {
			hasUS = true
		}
		if m == "eu.anthropic.claude-sonnet-4-6" {
			hasEU = true
		}
		if m == "ap.anthropic.claude-sonnet-4-6" {
			hasAP = true
		}
	}
	assert.True(t, hasUnprefixed, "should have unprefixed models")
	assert.True(t, hasUS, "should have US-prefixed models")
	assert.True(t, hasEU, "should have EU-prefixed models")
	assert.True(t, hasAP, "should have AP-prefixed models")
}

func TestToMessages(t *testing.T) {
	client := NewClient()

	msgs := []*chat.ChatCompletionMessage{
		{Role: chat.ChatMessageRoleSystem, Content: "You are helpful"},
		{Role: chat.ChatMessageRoleUser, Content: "Hello"},
		{Role: chat.ChatMessageRoleAssistant, Content: "Hi there"},
	}

	result := client.toMessages(msgs)
	require.Len(t, result, 3)

	// System messages map to the user role.
	assert.Equal(t, types.ConversationRoleUser, result[0].Role)
	assert.Equal(t, types.ConversationRoleUser, result[1].Role)
	assert.Equal(t, types.ConversationRoleAssistant, result[2].Role)
}

func TestToMessages_SkipsUnknownRoles(t *testing.T) {
	client := NewClient()

	msgs := []*chat.ChatCompletionMessage{
		{Role: "unknown_role", Content: "skip me"},
		{Role: chat.ChatMessageRoleUser, Content: "keep me"},
	}

	result := client.toMessages(msgs)
	require.Len(t, result, 1, "should skip unknown roles")
	assert.Equal(t, types.ConversationRoleUser, result[0].Role)
}

func TestToMessages_Empty(t *testing.T) {
	client := NewClient()
	result := client.toMessages(nil)
	assert.Empty(t, result)
}

// withMockEndpointsURL points botocoreEndpointsURL at url while fn runs. It
// writes a package variable, so tests that use it must not call t.Parallel().
func withMockEndpointsURL(url string, fn func()) {
	orig := botocoreEndpointsURL
	botocoreEndpointsURL = url
	defer func() { botocoreEndpointsURL = orig }()
	fn()
}

func TestFetchBedrockRegions_ValidJSON(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprint(w, `{"partitions":[{"services":{"bedrock":{"endpoints":{"us-east-1":{},"eu-west-1":{},"ap-southeast-1":{},"bedrock-us-east-1":{"hostname":"x"}}}}}]}`)
	}))
	defer server.Close()

	withMockEndpointsURL(server.URL, func() {
		regions := fetchBedrockRegions()
		assert.Contains(t, regions, "us-east-1")
		assert.Contains(t, regions, "eu-west-1")
		assert.Contains(t, regions, "ap-southeast-1")
		for _, r := range regions {
			assert.False(t, len(r) > 8 && r[:8] == "bedrock-", "should filter bedrock- prefix: %s", r)
		}
	})
}

func TestFetchBedrockRegions_HTTPError_ReturnsFallback(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusInternalServerError)
	}))
	defer server.Close()

	withMockEndpointsURL(server.URL, func() {
		regions := fetchBedrockRegions()
		assert.Equal(t, fallbackRegions, regions)
	})
}

func TestFetchBedrockRegions_InvalidJSON_ReturnsFallback(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprint(w, `{not valid json`)
	}))
	defer server.Close()

	withMockEndpointsURL(server.URL, func() {
		regions := fetchBedrockRegions()
		assert.Equal(t, fallbackRegions, regions)
	})
}

func TestFetchBedrockRegions_NoBedrock_ReturnsFallback(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprint(w, `{"partitions":[{"services":{"s3":{"endpoints":{"us-east-1":{}}}}}]}`)
	}))
	defer server.Close()

	withMockEndpointsURL(server.URL, func() {
		regions := fetchBedrockRegions()
		assert.Equal(t, fallbackRegions, regions)
	})
}

func TestFetchBedrockRegions_Unreachable_ReturnsFallback(t *testing.T) {
	withMockEndpointsURL("http://127.0.0.1:1", func() {
		regions := fetchBedrockRegions()
		assert.Equal(t, fallbackRegions, regions)
	})
}

func TestFetchBedrockRegions_EmptyEndpoints_ReturnsFallback(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprint(w, `{"partitions":[{"services":{"bedrock":{"endpoints":{}}}}]}`)
	}))
	defer server.Close()

	withMockEndpointsURL(server.URL, func() {
		regions := fetchBedrockRegions()
		assert.Equal(t, fallbackRegions, regions)
	})
}

func TestFetchBedrockRegions_ResultsSorted(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprint(w, `{"partitions":[{"services":{"bedrock":{"endpoints":{"us-west-2":{},"ap-northeast-1":{},"eu-central-1":{}}}}}]}`)
	}))
	defer server.Close()

	withMockEndpointsURL(server.URL, func() {
		regions := fetchBedrockRegions()
		require.Len(t, regions, 3)
		assert.Equal(t, "ap-northeast-1", regions[0])
		assert.Equal(t, "eu-central-1", regions[1])
		assert.Equal(t, "us-west-2", regions[2])
	})
}

func TestFallbackRegions_NotEmpty(t *testing.T) {
	assert.NotEmpty(t, fallbackRegions)
	for _, r := range fallbackRegions {
		assert.True(t, isValidAWSRegion(r), "fallback region %q should be valid", r)
	}
}

// roundTripFunc adapts a function to http.RoundTripper.
type roundTripFunc func(req *http.Request) (*http.Response, error)

func (f roundTripFunc) RoundTrip(req *http.Request) (*http.Response, error) {
	return f(req)
}
