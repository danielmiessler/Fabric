package cli

import (
	"os"
	"path/filepath"
	"runtime"
	"testing"
)

func TestCopyToClipboard(t *testing.T) {
	t.Skip("skipping test, because of docker env. in ci.")

	message := "test message"
	err := CopyToClipboard(message)
	if err != nil {
		t.Fatalf("CopyToClipboard() error = %v", err)
	}
}

func TestCreateOutputFile(t *testing.T) {

	fileName := "test_output.txt"
	message := "test message"
	err := CreateOutputFile(message, fileName)
	if err != nil {
		t.Fatalf("CreateOutputFile() error = %v", err)
	}

	t.Cleanup(func() { os.Remove(fileName) })

	data, err := os.ReadFile(fileName)
	if err != nil {
		t.Fatalf("failed to read output file: %v", err)
	}

	expected := message + "\n"
	if string(data) != expected {
		t.Fatalf("expected file contents %q, got %q", expected, data)
	}
}

func TestCreateOutputFileMessageWithTrailingNewline(t *testing.T) {
	fileName := "test_output_with_newline.txt"
	message := "test message with newline\n"

	if err := CreateOutputFile(message, fileName); err != nil {
		t.Fatalf("CreateOutputFile() error = %v", err)
	}
	t.Cleanup(func() { os.Remove(fileName) })

	data, err := os.ReadFile(fileName)
	if err != nil {
		t.Fatalf("failed to read output file: %v", err)
	}

	if string(data) != message {
		t.Fatalf("expected file contents %q, got %q", message, data)
	}
}

func TestCreateAudioOutputFileDoesNotOverwrite(t *testing.T) {
	path := filepath.Join(t.TempDir(), "speech")
	const original = "first\x00recording"
	must(t, CreateAudioOutputFile([]byte(original), path))
	if err := CreateAudioOutputFile([]byte("second"), path+".wav"); err == nil {
		t.Error("expected an error for an existing audio file")
	}
	data, err := os.ReadFile(path + ".wav")
	must(t, err)
	if string(data) != original {
		t.Errorf("saved %q, want %q", data, original)
	}
}

func TestCreateOutputFileConcurrent(t *testing.T) {
	path := filepath.Join(t.TempDir(), "reply")
	start := make(chan struct{})
	results := make(chan string)
	for _, text := range []string{"first reply", "second"} {
		go func() {
			<-start
			if CreateOutputFile(text, path) != nil {
				results <- ""
				return
			}
			results <- text
		}()
	}
	close(start)
	a, b := <-results, <-results
	if (a == "") == (b == "") {
		t.Fatalf("expected one successful writer, got %q and %q", a, b)
	}
	data, err := os.ReadFile(path)
	must(t, err)
	if string(data) != a+b+"\n" {
		t.Errorf("saved %q, want %q", data, a+b+"\n")
	}
	if runtime.GOOS != "windows" {
		info, err := os.Stat(path)
		must(t, err)
		if mode := info.Mode().Perm(); mode != 0o600 {
			t.Errorf("file mode = %o, want 0600", mode)
		}
	}
}
