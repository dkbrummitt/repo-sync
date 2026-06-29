package prompt

import (
	"bytes"
	"testing"
)

func TestAskOverwrite(t *testing.T) {
	tests := []struct {
		name           string
		input          string
		expectedResult OverwriteDecision
		expectedOutput string
	}{
		{
			name:           "Yes choice",
			input:          "y\n",
			expectedResult: OverwriteYes,
			expectedOutput: "Overwrite? (y)es / (n)o / (a)ll:",
		},
		{
			name:           "No choice",
			input:          "no\n",
			expectedResult: OverwriteNo,
			expectedOutput: "Overwrite? (y)es / (n)o / (a)ll:",
		},
		{
			name:           "All choice",
			input:          "a\n",
			expectedResult: OverwriteAll,
			expectedOutput: "Overwrite? (y)es / (n)o / (a)ll:",
		},
		{
			name:           "Invalid then Yes",
			input:          "invalid\ny\n",
			expectedResult: OverwriteYes,
			expectedOutput: "Invalid input. Please enter 'y', 'n', or 'a'.",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			in := bytes.NewBufferString(tt.input)
			out := &bytes.Buffer{}
			p := NewPrompter(in, out)

			res, err := p.AskOverwrite("foo.txt")
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}

			if res != tt.expectedResult {
				t.Errorf("expected decision %q, got %q", tt.expectedResult, res)
			}

			if !bytes.Contains(out.Bytes(), []byte(tt.expectedOutput)) {
				t.Errorf("expected output to contain %q, got %q", tt.expectedOutput, out.String())
			}
		})
	}
}

func TestAskDelete(t *testing.T) {
	tests := []struct {
		name           string
		input          string
		expectedResult bool
		expectedOutput string
	}{
		{
			name:           "Yes choice",
			input:          "y\n",
			expectedResult: true,
			expectedOutput: "Delete from destination?",
		},
		{
			name:           "No choice",
			input:          "no\n",
			expectedResult: false,
			expectedOutput: "Delete from destination?",
		},
		{
			name:           "Invalid then No",
			input:          "invalid\nn\n",
			expectedResult: false,
			expectedOutput: "Invalid input. Please enter 'y' or 'n'.",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			in := bytes.NewBufferString(tt.input)
			out := &bytes.Buffer{}
			p := NewPrompter(in, out)

			res, err := p.AskDelete("some/folder", true)
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}

			if res != tt.expectedResult {
				t.Errorf("expected delete confirmation %t, got %t", tt.expectedResult, res)
			}

			if !bytes.Contains(out.Bytes(), []byte(tt.expectedOutput)) {
				t.Errorf("expected output to contain %q, got %q", tt.expectedOutput, out.String())
			}
		})
	}
}
