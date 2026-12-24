package plugins

import (
	"bytes"
	"os"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestNewVendorPluginBase(t *testing.T) {
	configureCalled := false
	configureFunc := func() error {
		configureCalled = true
		return nil
	}

	plugin := NewVendorPluginBase("TestVendor", configureFunc)

	assert.Equal(t, "TestVendor", plugin.Name)
	assert.Equal(t, "TESTVENDOR_", plugin.EnvNamePrefix)
	assert.NotNil(t, plugin.ConfigureCustom)

	err := plugin.ConfigureCustom()
	assert.NoError(t, err)
	assert.True(t, configureCalled)
}

func TestNewVendorPluginBase_NilConfigure(t *testing.T) {
	plugin := NewVendorPluginBase("TestVendor", nil)

	assert.Equal(t, "TestVendor", plugin.Name)
	assert.Equal(t, "TESTVENDOR_", plugin.EnvNamePrefix)
	assert.Nil(t, plugin.ConfigureCustom)
}

func TestNewVendorPluginBase_EnvPrefixWithSpaces(t *testing.T) {
	plugin := NewVendorPluginBase("LM Studio", nil)

	assert.Equal(t, "LM Studio", plugin.Name)
	assert.Equal(t, "LM_STUDIO_", plugin.EnvNamePrefix)
}

func TestNewVendorPluginBase_EnvPrefixWithDots(t *testing.T) {
	plugin := NewVendorPluginBase("llama.cpp", nil)

	assert.Equal(t, "llama.cpp", plugin.Name)
	assert.Equal(t, "LLAMA_CPP_", plugin.EnvNamePrefix)
}

func TestConfigurable_AddSetting(t *testing.T) {
	conf := &PluginBase{
		Settings:      Settings{},
		Name:          "TestConfigurable",
		EnvNamePrefix: "TEST_",
	}

	setting := conf.AddSetting("test_setting", true)
	assert.Equal(t, "TEST_TEST_SETTING", setting.EnvVariable)
	assert.True(t, setting.Required)
	assert.Contains(t, conf.Settings, setting)
}

func TestConfigurable_Configure(t *testing.T) {
	setting := &Setting{
		EnvVariable: "TEST_SETTING",
		Required:    true,
	}
	conf := &PluginBase{
		Settings: Settings{setting},
		Name:     "TestConfigurable",
	}

	_ = os.Setenv("TEST_SETTING", "test_value")
	err := conf.Configure()
	assert.NoError(t, err)
	assert.Equal(t, "test_value", setting.Value)
}

func TestConfigurable_Setup(t *testing.T) {
	setting := &Setting{
		EnvVariable: "TEST_SETTING",
		Required:    false,
	}
	conf := &PluginBase{
		Settings: Settings{setting},
		Name:     "TestConfigurable",
	}

	err := conf.Setup()
	assert.NoError(t, err)
}

func TestSetting_IsValid(t *testing.T) {
	setting := &Setting{
		EnvVariable: "TEST_SETTING",
		Value:       "some_value",
		Required:    true,
	}

	assert.True(t, setting.IsValid())

	setting.Value = ""
	assert.False(t, setting.IsValid())
}

func TestSetting_Configure(t *testing.T) {
	_ = os.Setenv("TEST_SETTING", "test_value")
	setting := &Setting{
		EnvVariable: "TEST_SETTING",
		Required:    true,
	}
	err := setting.Configure()
	assert.NoError(t, err)
	assert.Equal(t, "test_value", setting.Value)
}

func TestSetting_FillEnvFileContent(t *testing.T) {
	buffer := &bytes.Buffer{}
	setting := &Setting{
		EnvVariable: "TEST_SETTING",
		Value:       "test_value",
	}
	setting.FillEnvFileContent(buffer)

	expected := "TEST_SETTING=test_value\n"
	assert.Equal(t, expected, buffer.String())
}

func TestSetting_Print(t *testing.T) {
	setting := &Setting{
		EnvVariable: "TEST_SETTING",
		Value:       "test_value",
	}
	expected := "TEST_SETTING: test_value\n"
	fmtOutput := captureOutput(func() {
		setting.Print()
	})
	assert.Equal(t, expected, fmtOutput)
}

func TestSetupQuestion_Ask(t *testing.T) {
	setting := &Setting{
		EnvVariable: "TEST_SETTING",
		Required:    true,
	}
	question := &SetupQuestion{
		Setting:  setting,
		Question: "Enter test setting:",
	}
	input := "user_value\n"
	fmtInput := captureInput(input)
	defer fmtInput()
	err := question.Ask("TestConfigurable")
	assert.NoError(t, err)
	assert.Equal(t, "user_value", setting.Value)
}

func TestSetupQuestion_Ask_Reset(t *testing.T) {
	// Reset a required field without error.
	setting := &Setting{
		EnvVariable: "TEST_RESET_SETTING",
		Value:       "existing_value",
		Required:    true,
	}
	question := &SetupQuestion{
		Setting:  setting,
		Question: "Enter test setting:",
	}
	input := "reset\n"
	fmtInput := captureInput(input)
	defer fmtInput()
	err := question.Ask("TestConfigurable")
	assert.NoError(t, err)
	assert.Equal(t, "", setting.Value)
}

func TestSetupQuestion_OnAnswerWithReset(t *testing.T) {
	tests := []struct {
		name        string
		setting     *Setting
		answer      string
		isReset     bool
		expectError bool
		expectValue string
	}{
		{
			name: "reset required field should not error",
			setting: &Setting{
				EnvVariable: "TEST_SETTING",
				Value:       "old_value",
				Required:    true,
			},
			answer:      "",
			isReset:     true,
			expectError: false,
			expectValue: "",
		},
		{
			name: "empty answer on required field should error",
			setting: &Setting{
				EnvVariable: "TEST_SETTING",
				Value:       "",
				Required:    true,
			},
			answer:      "",
			isReset:     false,
			expectError: true,
			expectValue: "",
		},
		{
			name: "valid answer on required field should not error",
			setting: &Setting{
				EnvVariable: "TEST_SETTING",
				Value:       "",
				Required:    true,
			},
			answer:      "new_value",
			isReset:     false,
			expectError: false,
			expectValue: "new_value",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			question := &SetupQuestion{
				Setting:  tt.setting,
				Question: "Test question",
			}
			err := question.OnAnswerWithReset(tt.answer, tt.isReset)
			if tt.expectError {
				assert.Error(t, err)
			} else {
				assert.NoError(t, err)
			}
			assert.Equal(t, tt.expectValue, tt.setting.Value)
		})
	}
}

func TestSettings_IsConfigured(t *testing.T) {
	settings := Settings{
		{EnvVariable: "TEST_SETTING1", Value: "value1", Required: true},
		{EnvVariable: "TEST_SETTING2", Value: "", Required: false},
	}

	assert.True(t, settings.IsConfigured())

	settings[0].Value = ""
	assert.False(t, settings.IsConfigured())
}

func TestSettings_Configure(t *testing.T) {
	_ = os.Setenv("TEST_SETTING", "test_value")
	settings := Settings{
		{EnvVariable: "TEST_SETTING", Required: true},
	}

	err := settings.Configure()
	assert.NoError(t, err)
	assert.Equal(t, "test_value", settings[0].Value)
}

func TestSettings_FillEnvFileContent(t *testing.T) {
	buffer := &bytes.Buffer{}
	settings := Settings{
		{EnvVariable: "TEST_SETTING", Value: "test_value"},
	}
	settings.FillEnvFileContent(buffer)

	expected := "TEST_SETTING=test_value\n"
	assert.Equal(t, expected, buffer.String())
}

func captureOutput(f func()) string {
	var buf bytes.Buffer
	stdout := os.Stdout
	r, w, _ := os.Pipe()
	os.Stdout = w
	f()
	_ = w.Close()
	os.Stdout = stdout
	_, _ = buf.ReadFrom(r)
	return buf.String()
}

func captureInput(input string) func() {
	r, w, _ := os.Pipe()
	_, _ = w.WriteString(input)
	_ = w.Close()
	stdin := os.Stdin
	os.Stdin = r
	return func() {
		os.Stdin = stdin
	}
}

func TestSetupQuestion_Ask_EmptyCarriageReturn(t *testing.T) {
	// Test that pressing Enter (\r) with a default value uses the default.
	setting := &Setting{
		EnvVariable: "TEST_CR_DEFAULT",
		Value:       "default_value",
		Required:    true,
	}
	question := &SetupQuestion{
		Setting:  setting,
		Question: "Enter test setting:",
	}
	input := "\r"
	fmtInput := captureInput(input)
	defer fmtInput()
	err := question.Ask("TestConfigurable")
	assert.NoError(t, err)
	assert.Equal(t, "default_value", setting.Value)
}

func TestReadLine_LineEndings(t *testing.T) {
	tests := []struct {
		name  string
		input string
		want  []string
	}{
		{
			name:  "LF line endings",
			input: "first\nsecond\n",
			want:  []string{"first", "second"},
		},
		{
			name:  "CRLF line endings",
			input: "first\r\nsecond\r\n",
			want:  []string{"first", "second"},
		},
		{
			name:  "CR line endings",
			input: "first\rsecond\r",
			want:  []string{"first", "second"},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			restore := captureInput(tt.input)
			defer restore()

			for _, want := range tt.want {
				got, err := readLine()
				assert.NoError(t, err)
				assert.Equal(t, want, got)
			}
		})
	}
}

func TestSetupQuestion_Ask_MasksSensitiveValue(t *testing.T) {
	setting := &Setting{
		EnvVariable: "TEST_SENSITIVE_API_KEY",
		Value:       "sk-synthetic-secret-1234",
		Sensitive:   true,
	}
	question := &SetupQuestion{Setting: setting, Question: "Enter key:"}
	restore := captureInput("\n")
	defer restore()
	out := captureOutput(func() {
		assert.NoError(t, question.Ask("TestConfigurable"))
	})
	assert.NotContains(t, out, "sk-synthetic-secret-1234")
	assert.Contains(t, out, MaskedValue)
	assert.Equal(t, "sk-synthetic-secret-1234", setting.Value)
	// A later Configure reads the env var, so it must hold the saved key, not the mask.
	assert.Equal(t, "sk-synthetic-secret-1234", os.Getenv(setting.EnvVariable))
}

func TestSetting_Print_MasksSensitiveValue(t *testing.T) {
	setting := &Setting{EnvVariable: "TEST_API_KEY", Value: "sk-synthetic-secret-1234", Sensitive: true}
	out := captureOutput(func() { setting.Print() })
	assert.NotContains(t, out, "sk-synthetic-secret-1234")
	assert.Contains(t, out, "TEST_API_KEY")
}

func TestPluginBase_AddSetting_MarksSecretNamesSensitive(t *testing.T) {
	p := &PluginBase{EnvNamePrefix: "V_"}
	assert.True(t, p.AddSetting("API Key", true).Sensitive)
	assert.True(t, p.AddSetting("access_token", false).Sensitive)
	assert.True(t, p.AddSetting("client secret", false).Sensitive)
	assert.False(t, p.AddSetting("API Base URL", false).Sensitive)
	assert.False(t, p.AddSetting("keyword", false).Sensitive)
}
