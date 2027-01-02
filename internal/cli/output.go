package cli

import (
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/atotto/clipboard"
	"github.com/danielmiessler/fabric/internal/domain"
	"github.com/danielmiessler/fabric/internal/i18n"
	debuglog "github.com/danielmiessler/fabric/internal/log"
)

var writeClipboard = clipboard.WriteAll

func (o *Flags) selectOutput(reply string) string {
	if o.Extract || o.ExtractLast {
		if code, found := domain.ExtractFencedCodeBlock(reply, o.ExtractLast); found {
			return code
		}
	}
	return reply
}

func CopyToClipboard(message string) (err error) {
	if err = writeClipboard(message); err != nil {
		err = fmt.Errorf(i18n.T("could_not_copy_to_clipboard"), err)
	}
	return
}

func checkOutputPathAvailable(path string) error {
	if path == "" {
		return nil
	}
	if _, err := os.Lstat(path); err == nil {
		return fmt.Errorf(i18n.T("file_already_exists_not_overwriting"), path)
	} else if !os.IsNotExist(err) {
		return err
	}
	return nil
}

func CreateOutputFile(message string, fileName string) (err error) {
	file, err := os.OpenFile(fileName, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o600)
	if os.IsExist(err) {
		err = fmt.Errorf(i18n.T("file_already_exists_not_overwriting"), fileName)
		return
	}
	if err != nil {
		err = fmt.Errorf(i18n.T("error_creating_file"), err)
		return
	}
	defer file.Close()
	if !strings.HasSuffix(message, "\n") {
		message += "\n"
	}
	if _, err = file.WriteString(message); err != nil {
		err = fmt.Errorf(i18n.T("error_writing_to_file"), err)
	} else {
		debuglog.Log("\n\n[Output written to file]\n")
	}
	return
}

// CreateAudioOutputFile creates a binary file for audio data
func CreateAudioOutputFile(audioData []byte, fileName string) (err error) {
	if filepath.Ext(fileName) == "" {
		fileName += ".wav"
	}

	// Another process may have created the file during the TTS call.
	file, err := os.OpenFile(fileName, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o666)
	if os.IsExist(err) {
		return fmt.Errorf(i18n.T("file_already_exists_not_overwriting"), fileName)
	}
	if err != nil {
		return fmt.Errorf(i18n.T("error_creating_audio_file"), err)
	}

	_, err = file.Write(audioData)
	if closeErr := file.Close(); err == nil {
		err = closeErr
	}
	if err != nil {
		err = fmt.Errorf(i18n.T("error_writing_audio_data"), err)
	}
	return
}

// IsAudioFormat checks if the filename suggests an audio format
func IsAudioFormat(fileName string) bool {
	ext := strings.ToLower(filepath.Ext(fileName))
	audioExts := []string{".wav", ".mp3", ".m4a", ".aac", ".ogg", ".flac"}
	return slices.Contains(audioExts, ext)
}
