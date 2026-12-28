package domain

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"time"

	"github.com/danielmiessler/fabric/internal/i18n"
	"github.com/gabriel-vasile/mimetype"
)

type Attachment struct {
	Type    *string `json:"type,omitempty"`
	Path    *string `json:"path,omitempty"`
	URL     *string `json:"url,omitempty"`
	Content []byte  `json:"content,omitempty"`
	ID      *string `json:"id,omitempty"`
}

func (a *Attachment) GetId() (ret string, err error) {
	if a.ID == nil {
		var hash string
		if a.Content != nil {
			hash = fmt.Sprintf("%x", sha256.Sum256(a.Content))
		} else if a.Path != nil {
			var content []byte
			if content, err = os.ReadFile(*a.Path); err != nil {
				return
			}
			hash = fmt.Sprintf("%x", sha256.Sum256(content))
		} else if a.URL != nil {
			data := map[string]string{"url": *a.URL}
			var jsonData []byte
			if jsonData, err = json.Marshal(data); err != nil {
				return
			}
			hash = fmt.Sprintf("%x", sha256.Sum256(jsonData))
		}
		a.ID = &hash
	}
	ret = *a.ID
	return
}

func (a *Attachment) ResolveType() (ret string, err error) {
	if a.Type != nil {
		ret = *a.Type
		return
	}
	if a.Path != nil {
		var mime *mimetype.MIME
		if mime, err = mimetype.DetectFile(*a.Path); err != nil {
			return
		}
		ret = mime.String()
		return
	}
	if a.URL != nil {
		var resp *http.Response
		if resp, err = http.Head(*a.URL); err != nil {
			return
		}
		defer resp.Body.Close()
		ret = resp.Header.Get("Content-Type")
		return
	}
	if a.Content != nil {
		ret = mimetype.Detect(a.Content).String()
		return
	}
	err = errors.New(i18n.T("attachment_no_type_no_content"))
	return
}

func (a *Attachment) ContentBytes() (ret []byte, err error) {
	if a.Content != nil {
		ret = a.Content
		return
	}
	if a.Path != nil {
		if ret, err = os.ReadFile(*a.Path); err != nil {
			return
		}
		return
	}
	if a.URL != nil {
		var resp *http.Response
		if resp, err = http.Get(*a.URL); err != nil {
			return
		}
		defer resp.Body.Close()
		if ret, err = io.ReadAll(resp.Body); err != nil {
			return
		}
		return
	}
	err = errors.New(i18n.T("attachment_no_content_available"))
	return
}

func (a *Attachment) Base64Content() (ret string, err error) {
	var content []byte
	if content, err = a.ContentBytes(); err != nil {
		return
	}
	ret = base64.StdEncoding.EncodeToString(content)
	return
}

// NewAttachment is NewAttachmentContext without a context. Its URL request
// runs until the attachment timeout.
func NewAttachment(value string) (ret *Attachment, err error) {
	return NewAttachmentContext(context.Background(), value)
}

// NewAttachmentContext loads the attachment. ctx ends the request for a URL, so
// the TUI can stop it when the user cancels the run.
func NewAttachmentContext(ctx context.Context, value string) (ret *Attachment, err error) {
	if isURL(value) {
		var mimeType string
		if mimeType, err = detectMimeTypeFromURL(ctx, value); err != nil {
			return
		}
		ret = &Attachment{
			Type: &mimeType,
			URL:  &value,
		}
		return
	}

	var absPath string
	if absPath, err = filepath.Abs(value); err != nil {
		return
	}
	if _, err = os.Stat(absPath); os.IsNotExist(err) {
		err = fmt.Errorf(i18n.T("attachment_file_not_exist"), value)
		return
	}

	var mimeType string
	if mimeType, err = detectMimeTypeFromFile(absPath); err != nil {
		return
	}
	ret = &Attachment{
		Type: &mimeType,
		Path: &absPath,
	}
	return
}

// attachmentTimeout bounds the request for a URL attachment. Without a bound, a
// server that does not answer blocks the run, and the TUI cannot leave it.
var attachmentTimeout = 30 * time.Second

func detectMimeTypeFromURL(ctx context.Context, url string) (string, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodHead, url, nil)
	if err != nil {
		return "", err
	}
	client := &http.Client{Timeout: attachmentTimeout}
	resp, err := client.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()
	mimeType := resp.Header.Get("Content-Type")
	if mimeType == "" {
		return "", errors.New(i18n.T("attachment_could_not_determine_mimetype"))
	}
	return mimeType, nil
}

func detectMimeTypeFromFile(path string) (string, error) {
	mime, err := mimetype.DetectFile(path)
	if err != nil {
		return "", err
	}
	return mime.String(), nil
}

func isURL(value string) bool {
	return bytes.Contains([]byte(value), []byte("://"))
}
