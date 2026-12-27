package openai

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"

	"github.com/danielmiessler/fabric/internal/chat"
	"github.com/danielmiessler/fabric/internal/domain"
	"github.com/openai/openai-go/v3/responses"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestShouldUseImageGeneration(t *testing.T) {
	client := NewClient()

	opts := &domain.ChatOptions{
		ImageFile: "output.png",
	}
	assert.True(t, client.shouldUseImageGeneration(opts), "Should use image generation when image file is specified")

	opts = &domain.ChatOptions{
		ImageFile: "",
	}
	assert.False(t, client.shouldUseImageGeneration(opts), "Should not use image generation when no image file is specified")
}

func TestAddImageGenerationTool(t *testing.T) {
	client := NewClient()

	opts := &domain.ChatOptions{
		ImageFile: "output.png",
	}
	tools := []responses.ToolUnionParam{}
	result := client.addImageGenerationTool(opts, tools)

	assert.Len(t, result, 1, "Should add one image generation tool")
	assert.NotNil(t, result[0].OfImageGeneration, "Should have image generation tool")
	assert.Equal(t, "image_generation", string(result[0].OfImageGeneration.Type))
	assert.Equal(t, "gpt-image-2.5-sunburst", result[0].OfImageGeneration.Model)
	assert.Equal(t, "png", result[0].OfImageGeneration.OutputFormat)

	opts = &domain.ChatOptions{
		ImageFile: "",
	}
	tools = []responses.ToolUnionParam{}
	result = client.addImageGenerationTool(opts, tools)

	assert.Len(t, result, 0, "Should not add image generation tool when not needed")
}

func TestBuildResponseParams_WithImageGeneration(t *testing.T) {
	client := NewClient()
	opts := &domain.ChatOptions{
		Model:     "gpt-image-2.5-sunburst",
		ImageFile: "output.png",
	}

	msgs := []*chat.ChatCompletionMessage{
		{Role: "user", Content: "Generate an image of a cat"},
	}

	params := client.buildResponseParams(msgs, opts)

	assert.NotNil(t, params.Tools, "Expected tools when image generation is enabled")

	hasImageTool := false
	for _, tool := range params.Tools {
		if tool.OfImageGeneration != nil {
			hasImageTool = true
			assert.Equal(t, "image_generation", string(tool.OfImageGeneration.Type))
			assert.Equal(t, "gpt-image-2.5-sunburst", tool.OfImageGeneration.Model)
			break
		}
	}
	assert.True(t, hasImageTool, "Should have image generation tool")
}

func TestBuildResponseParams_WithBothSearchAndImage(t *testing.T) {
	client := NewClient()
	opts := &domain.ChatOptions{
		Model:          "gpt-image-2.5-sunburst",
		Search:         true,
		SearchLocation: "America/Los_Angeles",
		ImageFile:      "output.png",
	}

	msgs := []*chat.ChatCompletionMessage{
		{Role: "user", Content: "Search for cat images and generate one"},
	}

	params := client.buildResponseParams(msgs, opts)

	assert.NotNil(t, params.Tools, "Expected tools when both search and image generation are enabled")
	assert.Len(t, params.Tools, 2, "Should have both search and image generation tools")

	hasSearchTool := false
	hasImageTool := false

	for _, tool := range params.Tools {
		if tool.OfWebSearchPreview != nil {
			hasSearchTool = true
		}
		if tool.OfImageGeneration != nil {
			hasImageTool = true
		}
	}

	assert.True(t, hasSearchTool, "Should have web search tool")
	assert.True(t, hasImageTool, "Should have image generation tool")
}

func TestGetOutputFormatFromExtension(t *testing.T) {
	tests := []struct {
		name           string
		imagePath      string
		expectedFormat string
	}{
		{
			name:           "PNG extension",
			imagePath:      "/tmp/output.png",
			expectedFormat: "png",
		},
		{
			name:           "WEBP extension",
			imagePath:      "/tmp/output.webp",
			expectedFormat: "webp",
		},
		{
			name:           "JPG extension",
			imagePath:      "/tmp/output.jpg",
			expectedFormat: "jpeg",
		},
		{
			name:           "JPEG extension",
			imagePath:      "/tmp/output.jpeg",
			expectedFormat: "jpeg",
		},
		{
			name:           "Uppercase PNG extension",
			imagePath:      "/tmp/output.PNG",
			expectedFormat: "png",
		},
		{
			name:           "Mixed case JPEG extension",
			imagePath:      "/tmp/output.JpEg",
			expectedFormat: "jpeg",
		},
		{
			name:           "Empty path",
			imagePath:      "",
			expectedFormat: "png",
		},
		{
			name:           "No extension",
			imagePath:      "/tmp/output",
			expectedFormat: "png",
		},
		{
			name:           "Unsupported extension",
			imagePath:      "/tmp/output.gif",
			expectedFormat: "png",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := getOutputFormatFromExtension(tt.imagePath)
			assert.Equal(t, tt.expectedFormat, result)
		})
	}
}

func TestAddImageGenerationToolWithDynamicFormat(t *testing.T) {
	client := NewClient()

	tests := []struct {
		name           string
		imageFile      string
		expectedFormat string
	}{
		{
			name:           "PNG file",
			imageFile:      "/tmp/output.png",
			expectedFormat: "png",
		},
		{
			name:           "WEBP file",
			imageFile:      "/tmp/output.webp",
			expectedFormat: "webp",
		},
		{
			name:           "JPG file",
			imageFile:      "/tmp/output.jpg",
			expectedFormat: "jpeg",
		},
		{
			name:           "JPEG file",
			imageFile:      "/tmp/output.jpeg",
			expectedFormat: "jpeg",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			opts := &domain.ChatOptions{
				ImageFile: tt.imageFile,
			}

			tools := client.addImageGenerationTool(opts, []responses.ToolUnionParam{})

			assert.Len(t, tools, 1, "Should have one tool")
			assert.NotNil(t, tools[0].OfImageGeneration, "Should be image generation tool")
			assert.Equal(t, tt.expectedFormat, tools[0].OfImageGeneration.OutputFormat, "Output format should match file extension")
		})
	}
}

func TestSupportsImageGeneration(t *testing.T) {
	tests := []struct {
		name     string
		model    string
		expected bool
	}{
		{
			name:     "gpt-4o does not support image generation (deprecated)",
			model:    "gpt-4o",
			expected: false,
		},
		{
			name:     "gpt-4o-mini does not support image generation (deprecated)",
			model:    "gpt-4o-mini",
			expected: false,
		},
		{
			name:     "gpt-4.1 does not support image generation (deprecated)",
			model:    "gpt-4.1",
			expected: false,
		},
		{
			name:     "gpt-4.1-mini does not support image generation (deprecated)",
			model:    "gpt-4.1-mini",
			expected: false,
		},
		{
			name:     "gpt-5.6-luna supports image generation",
			model:    "gpt-5.6-luna",
			expected: true,
		},
		{
			name:     "o3 supports image generation",
			model:    "o3",
			expected: true,
		},
		{
			name:     "gpt-5 supports image generation",
			model:    "gpt-5",
			expected: true,
		},
		{
			name:     "gpt-5-nano supports image generation",
			model:    "gpt-5-nano",
			expected: true,
		},
		{
			name:     "gpt-5.2 supports image generation",
			model:    "gpt-5.2",
			expected: true,
		},
		{
			name:     "o1 does not support image generation",
			model:    "o1",
			expected: false,
		},
		{
			name:     "o1-mini does not support image generation",
			model:    "o1-mini",
			expected: false,
		},
		{
			name:     "o3-mini does not support image generation",
			model:    "o3-mini",
			expected: false,
		},
		{
			name:     "gpt-4 does not support image generation",
			model:    "gpt-4",
			expected: false,
		},
		{
			name:     "gpt-3.5-turbo does not support image generation",
			model:    "gpt-3.5-turbo",
			expected: false,
		},
		{
			name:     "empty model does not support image generation",
			model:    "",
			expected: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := supportsImageGeneration(tt.model)
			assert.Equal(t, tt.expected, result)
		})
	}
}

func TestModelValidationLogic(t *testing.T) {
	t.Run("Unsupported model with image file should return validation error", func(t *testing.T) {
		opts := &domain.ChatOptions{
			Model:     "o1-mini",
			ImageFile: "/tmp/output.png",
		}

		if opts.ImageFile != "" && !supportsImageGeneration(opts.Model) {
			err := fmt.Errorf("model '%s' does not support image generation. Supported models: %s", opts.Model, strings.Join(ImageGenerationSupportedModels, ", "))

			assert.Contains(t, err.Error(), "does not support image generation")
			assert.Contains(t, err.Error(), "o1-mini")
			assert.Contains(t, err.Error(), "Supported models:")
		} else {
			t.Error("Expected validation to trigger")
		}
	})

	t.Run("Supported model with image file should not trigger validation", func(t *testing.T) {
		opts := &domain.ChatOptions{
			Model:     "gpt-5.2",
			ImageFile: "/tmp/output.png",
		}

		shouldFail := opts.ImageFile != "" && !supportsImageGeneration(opts.Model)
		assert.False(t, shouldFail, "Validation should not trigger for supported model")
	})

	t.Run("Unsupported model without image file should not trigger validation", func(t *testing.T) {
		opts := &domain.ChatOptions{
			Model:     "o1-mini",
			ImageFile: "",
		}

		shouldFail := opts.ImageFile != "" && !supportsImageGeneration(opts.Model)
		assert.False(t, shouldFail, "Validation should not trigger when no image file is specified")
	})
}

func TestAddImageGenerationToolWithUserParameters(t *testing.T) {
	client := NewClient()

	tests := []struct {
		name     string
		opts     *domain.ChatOptions
		expected map[string]any
	}{
		{
			name: "All parameters specified",
			opts: &domain.ChatOptions{
				ImageFile:        "/tmp/test.png",
				ImageSize:        "1536x1024",
				ImageQuality:     "high",
				ImageBackground:  "transparent",
				ImageCompression: 0, // Not applicable for PNG
			},
			expected: map[string]any{
				"size":          "1536x1024",
				"quality":       "high",
				"background":    "transparent",
				"output_format": "png",
			},
		},
		{
			name: "JPEG with compression",
			opts: &domain.ChatOptions{
				ImageFile:        "/tmp/test.jpg",
				ImageSize:        "1024x1024",
				ImageQuality:     "medium",
				ImageBackground:  "opaque",
				ImageCompression: 75,
			},
			expected: map[string]any{
				"size":               "1024x1024",
				"quality":            "medium",
				"background":         "opaque",
				"output_format":      "jpeg",
				"output_compression": int64(75),
			},
		},
		{
			name: "Only some parameters specified",
			opts: &domain.ChatOptions{
				ImageFile:    "/tmp/test.webp",
				ImageQuality: "low",
			},
			expected: map[string]any{
				"quality":       "low",
				"output_format": "webp",
			},
		},
		{
			name: "No parameters specified (defaults)",
			opts: &domain.ChatOptions{
				ImageFile: "/tmp/test.png",
			},
			expected: map[string]any{
				"output_format": "png",
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tools := client.addImageGenerationTool(tt.opts, []responses.ToolUnionParam{})

			assert.Len(t, tools, 1)
			assert.NotNil(t, tools[0].OfImageGeneration)

			tool := tools[0].OfImageGeneration

			assert.Equal(t, "gpt-image-2.5-sunburst", tool.Model)
			assert.Equal(t, tt.expected["output_format"], tool.OutputFormat)

			if expectedSize, ok := tt.expected["size"]; ok {
				assert.Equal(t, expectedSize, tool.Size)
			} else {
				assert.Empty(t, tool.Size, "Size should not be set when not specified")
			}

			if expectedQuality, ok := tt.expected["quality"]; ok {
				assert.Equal(t, expectedQuality, tool.Quality)
			} else {
				assert.Empty(t, tool.Quality, "Quality should not be set when not specified")
			}

			if expectedBackground, ok := tt.expected["background"]; ok {
				assert.Equal(t, expectedBackground, tool.Background)
			} else {
				assert.Empty(t, tool.Background, "Background should not be set when not specified")
			}

			if expectedCompression, ok := tt.expected["output_compression"]; ok {
				assert.Equal(t, expectedCompression, tool.OutputCompression.Value)
			} else {
				assert.Equal(t, int64(0), tool.OutputCompression.Value, "Compression should not be set when not specified")
			}
		})
	}
}

func TestCheckImageGenerationCompatibility(t *testing.T) {
	oldStderr := os.Stderr
	r, w, _ := os.Pipe()
	os.Stderr = w

	tests := []struct {
		name          string
		model         string
		expectWarning bool
		expectedText  string
	}{
		{
			name:          "Supported model - no warning",
			model:         "gpt-5.2",
			expectWarning: false,
		},
		{
			name:          "Unsupported model - warning expected",
			model:         "o1-mini",
			expectWarning: true,
			expectedText:  "Warning: Model 'o1-mini' does not support image generation",
		},
		{
			name:          "Another unsupported model - warning expected",
			model:         "gpt-3.5-turbo",
			expectWarning: true,
			expectedText:  "Warning: Model 'gpt-3.5-turbo' does not support image generation",
		},
		{
			name:          "Supported o3 model - no warning",
			model:         "o3",
			expectWarning: false,
		},
		{
			name:          "Empty model - warning expected",
			model:         "",
			expectWarning: true,
			expectedText:  "Warning: Model '' does not support image generation",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			r, w, _ = os.Pipe()
			os.Stderr = w

			checkImageGenerationCompatibility(tt.model)

			w.Close()
			var buf bytes.Buffer
			buf.ReadFrom(r)
			output := buf.String()

			if tt.expectWarning {
				assert.NotEmpty(t, output, "Expected warning output for unsupported model")
				assert.Contains(t, output, tt.expectedText, "Warning message should contain model name")
				assert.Contains(t, output, "Supported models:", "Warning should mention supported models")
				assert.Contains(t, output, "gpt-5.2", "Warning should suggest gpt-5.2")
			} else {
				assert.Empty(t, output, "No warning expected for supported model")
			}
		})
	}

	os.Stderr = oldStderr
}

func TestSendResponses_WithWarningIntegration(t *testing.T) {
	const replyText = "Here is the reply"
	imageBytes := []byte("fake png data")

	tests := []struct {
		name          string
		model         string
		imageFile     string
		expectWarning bool
		expectError   bool
		expectedError string
	}{
		{
			name:          "Unsupported model with image - warning then error",
			model:         "o1-mini",
			imageFile:     "test.png",
			expectWarning: true,
			expectError:   true,
			expectedError: "model 'o1-mini' does not support image generation",
		},
		{
			name:          "Supported model with image - no warning, no error",
			model:         "gpt-5.2",
			imageFile:     "test.png",
			expectWarning: false,
			expectError:   false,
		},
		{
			name:          "Unsupported model without image - no warning, no error",
			model:         "o1-mini",
			imageFile:     "",
			expectWarning: false,
			expectError:   false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var requests atomic.Int32
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				requests.Add(1)
				assert.Equal(t, http.MethodPost, r.Method)
				assert.Equal(t, "/responses", r.URL.Path)

				var body struct {
					Model string `json:"model"`
					Tools []struct {
						Type string `json:"type"`
					} `json:"tools"`
				}
				assert.NoError(t, json.NewDecoder(r.Body).Decode(&body))
				assert.Equal(t, tt.model, body.Model)

				output := `{"type":"message","id":"msg_1","role":"assistant","status":"completed","content":[{"type":"output_text","text":"` + replyText + `","annotations":[]}]}`
				if tt.imageFile == "" {
					assert.Empty(t, body.Tools)
				} else {
					if assert.Len(t, body.Tools, 1) {
						assert.Equal(t, ImageGenerationToolType, body.Tools[0].Type)
					}
					output = `{"type":"image_generation_call","id":"ig_1","status":"completed","result":"` + base64.StdEncoding.EncodeToString(imageBytes) + `"},` + output
				}
				w.Header().Set("Content-Type", "application/json")
				fmt.Fprintf(w, `{"id":"resp_1","object":"response","status":"completed","model":%q,"output":[%s]}`, tt.model, output)
			}))
			t.Cleanup(server.Close)
			client := newConfiguredOpenAITestClient(t, server.URL, true)

			opts := &domain.ChatOptions{Model: tt.model}
			if tt.imageFile != "" {
				opts.ImageFile = filepath.Join(t.TempDir(), tt.imageFile)
			}

			msgs := []*chat.ChatCompletionMessage{
				{Role: "user", Content: "Generate an image"},
			}

			oldStderr := os.Stderr
			r, w, err := os.Pipe()
			require.NoError(t, err)
			t.Cleanup(func() {
				os.Stderr = oldStderr
				w.Close()
				r.Close()
			})
			os.Stderr = w

			ret, err := client.sendResponses(context.TODO(), msgs, opts)

			w.Close()
			os.Stderr = oldStderr
			var buf bytes.Buffer
			_, readErr := buf.ReadFrom(r)
			require.NoError(t, readErr)
			warningOutput := buf.String()

			if tt.expectWarning {
				assert.NotEmpty(t, warningOutput, "Expected warning output")
				assert.Contains(t, warningOutput, "Warning: Model '"+tt.model+"' does not support image generation")
			} else {
				assert.Empty(t, warningOutput, "No warning expected")
			}

			if tt.expectError {
				assert.Zero(t, requests.Load(), "An unsupported model must not send a request")
				require.Error(t, err, "Expected error for unsupported model with image")
				assert.Contains(t, err.Error(), tt.expectedError)
				return
			}

			require.NoError(t, err)
			assert.Equal(t, replyText, ret)
			assert.EqualValues(t, 1, requests.Load())
			if tt.imageFile != "" {
				saved, err := os.ReadFile(opts.ImageFile)
				require.NoError(t, err)
				assert.Equal(t, imageBytes, saved)
			}
		})
	}
}
