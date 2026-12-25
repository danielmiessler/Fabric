package util

import (
	"context"
	"encoding/base64"
	"errors"
	"fmt"
	"io"
	"net/http"
	neturl "net/url"
	"path"
	"strings"
	"syscall"
	"time"

	"github.com/danielmiessler/fabric/internal/i18n"
)

// attachmentFetchTimeout is the time limit for one attachment fetch. It
// includes the dial and the redirects.
const attachmentFetchTimeout = 30 * time.Second

// MaxAttachmentSize is the maximum size of a remote file that LoadAttachment
// reads.
const MaxAttachmentSize = 20 << 20

// LoadAttachment returns the bytes of an attachment URL: a base64 data URL,
// or an http or https URL. control is the Control function of the dialer, as
// in NewPublicHTTPClient.
func LoadAttachment(ctx context.Context, url string, control func(network, address string, c syscall.RawConn) error) (ret []byte, err error) {
	if strings.HasPrefix(url, "data:") {
		parts := strings.SplitN(url, ",", 2)
		if len(parts) != 2 {
			err = errors.New(i18n.T("ollama_invalid_data_url_format"))
			return
		}
		if ret, err = base64.StdEncoding.DecodeString(parts[1]); err != nil {
			err = fmt.Errorf("%s", fmt.Sprintf(i18n.T("ollama_failed_decode_data_url"), err))
		}
		return
	}

	var req *http.Request
	if req, err = http.NewRequestWithContext(ctx, http.MethodGet, url, nil); err != nil {
		return
	}

	// The URL comes from the session content. Thus use a client that connects
	// only to public addresses. This client has no vendor transport, thus the
	// API key of the vendor does not go to the host of the file.
	var resp *http.Response
	if resp, err = NewPublicHTTPClient(attachmentFetchTimeout, control).Do(req); err != nil {
		return
	}
	defer resp.Body.Close()

	if resp.StatusCode >= http.StatusBadRequest {
		err = fmt.Errorf("%s", fmt.Sprintf(i18n.T("ollama_failed_fetch_image"), url, resp.Status))
		return
	}

	if ret, err = io.ReadAll(io.LimitReader(resp.Body, MaxAttachmentSize+1)); err != nil {
		return
	}
	if len(ret) > MaxAttachmentSize {
		ret = nil
		err = fmt.Errorf(i18n.T("ollama_image_too_large"), url, MaxAttachmentSize)
	}
	return
}

// IsPDFURL returns true if the URL path has a .pdf extension. It does not send a
// request to read the Content-Type header, so it does not find a PDF at a path
// with no extension, such as /documents/12345.
func IsPDFURL(url string) bool {
	parsedURL, err := neturl.Parse(url)
	if err != nil {
		return false
	}
	return strings.EqualFold(path.Ext(parsedURL.Path), ".pdf")
}
