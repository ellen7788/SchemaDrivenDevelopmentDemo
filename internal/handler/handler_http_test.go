package handler_test

import (
	"context"
	"encoding/json"
	"mime"
	"net/http"
	"net/http/httptest"
	"reflect"
	"slices"
	"strings"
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
	want := []widget{{ID: "550e8400-e29b-41d4-a716-446655440000", Weight: 100, Color: "red"}}
	if !slices.Equal(got.Items, want) {
		t.Errorf("GET /widgets: items = %+v, want %+v", got.Items, want)
	}
}

// Accept valid writes so the test exercises ogen's request decoding and validation.
type validationHandler struct {
	handler.Handler
}

func (validationHandler) WidgetsCreate(_ context.Context, req *api.Widget) (*api.Widget, error) {
	return req, nil
}

func (validationHandler) WidgetsUpdate(_ context.Context, req *api.WidgetMergePatchUpdate, params api.WidgetsUpdateParams) (*api.Widget, error) {
	return &api.Widget{ID: params.ID, Weight: req.Weight.Or(10), Color: api.WidgetColorRed}, nil
}

func TestWidgetRequestValidation(t *testing.T) {
	t.Parallel()

	srv, err := api.NewServer(&validationHandler{})
	if err != nil {
		t.Fatal(err)
	}

	const id = "550e8400-e29b-41d4-a716-446655440000"
	const path = "/widgets/" + id
	for _, tt := range []struct {
		name, method, path, body string
		want                     int
	}{
		{"create minimum weight", http.MethodPost, "/widgets", `{"id":"` + id + `","weight":1,"color":"red"}`, http.StatusOK},
		{"create invalid ID", http.MethodPost, "/widgets", `{"id":"1","weight":1,"color":"red"}`, http.StatusBadRequest},
		{"create zero weight", http.MethodPost, "/widgets", `{"id":"` + id + `","weight":0,"color":"red"}`, http.StatusBadRequest},
		{"patch invalid path ID", http.MethodPatch, "/widgets/1", `{}`, http.StatusBadRequest},
		{"patch invalid body ID", http.MethodPatch, path, `{"id":"1"}`, http.StatusBadRequest},
		{"patch omitted weight", http.MethodPatch, path, `{}`, http.StatusOK},
		{"patch minimum weight", http.MethodPatch, path, `{"weight":1}`, http.StatusOK},
		{"patch zero weight", http.MethodPatch, path, `{"weight":0}`, http.StatusBadRequest},
	} {
		t.Run(tt.name, func(t *testing.T) {
			req := httptest.NewRequestWithContext(t.Context(), tt.method, tt.path, strings.NewReader(tt.body))
			contentType := "application/json"
			if tt.method == http.MethodPatch {
				contentType = "application/merge-patch+json"
			}
			req.Header.Set("Content-Type", contentType)
			rec := httptest.NewRecorder()
			srv.ServeHTTP(rec, req)
			if rec.Code != tt.want {
				t.Errorf("status = %d, want %d; body = %s", rec.Code, tt.want, rec.Body)
			}
		})
	}
}

func TestWarehouseAndInventory(t *testing.T) {
	t.Parallel()

	srv, err := api.NewServer(&handler.Handler{})
	if err != nil {
		t.Fatal(err)
	}

	const warehouseID = "da115c28-8183-4b32-98de-15a04a7610de"
	const widgetID = "550e8400-e29b-41d4-a716-446655440000"
	const inventory = `{"items":[{"warehouseId":"` + warehouseID + `","widgetId":"` + widgetID + `","quantity":12}]}`
	for _, tt := range []struct {
		path   string
		status int
		body   string
	}{
		{"/warehouses", http.StatusOK, `{"items":[{"id":"` + warehouseID + `","name":"Tokyo"}]}`},
		{"/inventory", http.StatusOK, inventory},
		{"/inventory?warehouseId=" + warehouseID, http.StatusOK, inventory},
		{"/inventory?warehouseId=" + widgetID, http.StatusOK, `{"items":[]}`},
		{"/inventory?warehouseId=invalid", http.StatusBadRequest, ""},
	} {
		t.Run(tt.path, func(t *testing.T) {
			req := httptest.NewRequestWithContext(t.Context(), http.MethodGet, tt.path, nil)
			rec := httptest.NewRecorder()
			srv.ServeHTTP(rec, req)
			if rec.Code != tt.status {
				t.Fatalf("status = %d, want %d; body = %s", rec.Code, tt.status, rec.Body)
			}
			if tt.body != "" {
				var got, want any
				if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil {
					t.Fatal(err)
				}
				if err := json.Unmarshal([]byte(tt.body), &want); err != nil {
					t.Fatal(err)
				}
				if !reflect.DeepEqual(got, want) {
					t.Errorf("body = %s, want %s", rec.Body, tt.body)
				}
			}
		})
	}
}
