package keystone

import (
	"errors"
	"io"
	"net/http"
	"strings"
	"testing"
)

func TestUploadError(t *testing.T) {
	resp := &http.Response{StatusCode: http.StatusInternalServerError, Body: io.NopCloser(strings.NewReader("InternalError"))}
	err := UploadError(resp, nil)
	if err == nil || err.Error() != "upload failed, status code: 500 body: InternalError" {
		t.Fatalf("got %v", err)
	}

	if err := UploadError(&http.Response{StatusCode: http.StatusOK, Body: http.NoBody}, nil); err != nil {
		t.Fatalf("200: got %v", err)
	}

	sendErr := errors.New("connection reset")
	if err := UploadError(nil, sendErr); err != sendErr {
		t.Fatalf("send error: got %v", err)
	}
}
