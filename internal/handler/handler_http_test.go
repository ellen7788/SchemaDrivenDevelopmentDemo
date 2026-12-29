package handler_test

import (
	"encoding/json"
	"mime"
	"net/http"
	"net/http/httptest"
	"slices"
	"testing"

	"github.com/ellen7788/SchemaDrivenDevelopmentDemo/internal/api"
	"github.com/ellen7788/SchemaDrivenDevelopmentDemo/internal/handler"
)

func TestGetWidgets(t *testing.T) {
	t.Parallel()

	srv, err := api.NewServer(&handler.Handler{})
	if err != nil {
		t.Fatalf("api.NewServer(): %v", err)
	}

	req := httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/widgets", nil)
	rec := httptest.NewRecorder()
	srv.ServeHTTP(rec, req)
	res := rec.Result()
	defer res.Body.Close()

	if res.StatusCode != http.StatusOK {
		t.Fatalf("GET /widgets: status = %d, want 200; body = %s", res.StatusCode, rec.Body)
	}
	contentType := res.Header.Get("Content-Type")
	if mediaType, _, err := mime.ParseMediaType(contentType); err != nil || mediaType != "application/json" {
		t.Errorf("GET /widgets: Content-Type = %q, want application/json", contentType)
	}

	type widget struct {
		ID     string `json:"id"`
		Weight int    `json:"weight"`
		Color  string `json:"color"`
	}
	var got struct {
		Items []widget `json:"items"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil {
		t.Fatalf("GET /widgets: decode response: %v", err)
	}
	want := []widget{{ID: "1", Weight: 100, Color: "red"}}
	if !slices.Equal(got.Items, want) {
		t.Errorf("GET /widgets: items = %+v, want %+v", got.Items, want)
	}
}
