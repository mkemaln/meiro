package acrcloud

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestRecognizeParsesHummingResult(t *testing.T) {
	var signature, dataType, sampleBytes string
	srv := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if err := r.ParseMultipartForm(1 << 20); err != nil {
			t.Errorf("parse form: %v", err)
		}
		signature = r.FormValue("signature")
		dataType = r.FormValue("data_type")
		sampleBytes = r.FormValue("sample_bytes")
		w.Header().Set("Content-Type", "application/json")
		io.WriteString(w, `{"status":{"code":0,"msg":"Success"},"metadata":{"humming":[{"title":"Yellow","artists":[{"name":"Coldplay"}],"score":"0.92","external_metadata":{"youtube":{"vid":"vid-1"}}}]}}`)
	}))
	defer srv.Close()

	recognizer, err := New(Config{
		Host:         strings.TrimPrefix(srv.URL, "https://"),
		AccessKey:    "key",
		AccessSecret: "secret",
		Client:       srv.Client(),
	})
	if err != nil {
		t.Fatal(err)
	}
	candidates, err := recognizer.Recognize(context.Background(), []byte("wav-bytes"))
	if err != nil {
		t.Fatal(err)
	}
	if len(candidates) != 1 || candidates[0].Title != "Yellow" || candidates[0].Artist != "Coldplay" || candidates[0].VideoID != "vid-1" || candidates[0].Score != 0.92 {
		t.Fatalf("unexpected candidates: %+v", candidates)
	}
	if dataType != "audio" || sampleBytes != "9" || signature == "" {
		t.Fatalf("bad request: data_type=%q bytes=%q signature=%q", dataType, sampleBytes, signature)
	}
}

func TestNewRejectsMissingCredentials(t *testing.T) {
	if _, err := New(Config{Host: "example.com"}); err == nil {
		t.Fatal("expected an error for missing credentials")
	}
}
