package template

import (
	"testing"
)

func TestTextPlugin(t *testing.T) {
	plugin := &TextPlugin{}

	tests := []struct {
		name      string
		operation string
		value     string
		want      string
		wantErr   bool
	}{
		{
			name:      "upper basic",
			operation: "upper",
			value:     "hello",
			want:      "HELLO",
		},
		{
			name:      "upper mixed case",
			operation: "upper",
			value:     "hElLo",
			want:      "HELLO",
		},

		{
			name:      "lower basic",
			operation: "lower",
			value:     "HELLO",
			want:      "hello",
		},
		{
			name:      "lower mixed case",
			operation: "lower",
			value:     "hElLo",
			want:      "hello",
		},

		{
			name:      "title basic",
			operation: "title",
			value:     "hello world",
			want:      "Hello World",
		},
		{
			name:      "title with apostrophe",
			operation: "title",
			value:     "o'reilly's book",
			want:      "O'Reilly's Book",
		},
		{
			name:      "title contraction at end",
			operation: "title",
			value:     "don't",
			want:      "Don't",
		},
		{
			name:      "title contractions before a space or punctuation",
			operation: "title",
			value:     "it's what we're after, isn't it? i'll say they've won",
			want:      "It's What We're After, Isn't It? I'll Say They've Won",
		},
		{
			name:      "title typographic apostrophe",
			operation: "title",
			value:     "it’s o’reilly’s",
			want:      "It’s O’Reilly’s",
		},
		{
			name:      "title quoted words",
			operation: "title",
			value:     "'tis the 'quoted' word",
			want:      "'Tis The 'Quoted' Word",
		},
		{
			name:      "title ordinals",
			operation: "title",
			value:     "the 1st, 2nd, 3rd and 4th place",
			want:      "The 1st, 2nd, 3rd And 4th Place",
		},
		{
			name:      "title decades",
			operation: "title",
			value:     "from the 1970s to the 1990's",
			want:      "From The 1970s To The 1990's",
		},
		{
			name:      "title letter after digit",
			operation: "title",
			value:     "3d model",
			want:      "3D Model",
		},
		{
			name:      "title single-letter words",
			operation: "title",
			value:     "a guide to vitamin c in food",
			want:      "A Guide To Vitamin C In Food",
		},
		{
			name:      "title combining mark",
			operation: "title",
			value:     "re\u0301sume\u0301s here",
			want:      "Re\u0301sume\u0301s Here",
		},

		{
			name:      "trim spaces",
			operation: "trim",
			value:     "  hello  ",
			want:      "hello",
		},
		{
			name:      "trim newlines",
			operation: "trim",
			value:     "\nhello\n",
			want:      "hello",
		},

		{
			name:      "empty value",
			operation: "upper",
			value:     "",
			wantErr:   true,
		},
		{
			name:      "unknown operation",
			operation: "invalid",
			value:     "test",
			wantErr:   true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := plugin.Apply(tt.operation, tt.value)

			if (err != nil) != tt.wantErr {
				t.Errorf("TextPlugin.Apply() error = %v, wantErr %v", err, tt.wantErr)
				return
			}

			if err == nil && got != tt.want {
				t.Errorf("TextPlugin.Apply() = %q, want %q", got, tt.want)
			}
		})
	}
}
