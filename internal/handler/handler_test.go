package handler_test

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/ellen7788/SchemaDrivenDevelopmentDemo/internal/api"
	"github.com/ellen7788/SchemaDrivenDevelopmentDemo/internal/handler"
)

func TestWidgetsList(t *testing.T) {
	srv, err := api.NewServer(&handler.Handler{})
	if err != nil {
		t.Fatal(err)
	}

	rec := httptest.NewRecorder()
	srv.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/widgets", nil))
	if rec.Code != http.StatusOK {
		t.Fatalf("GET /widgets: status %d, body %s", rec.Code, rec.Body)
	}

	var got api.WidgetList
	if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil {
		t.Fatal(err)
	}
	want := api.Widget{ID: "1", Weight: 100, Color: api.WidgetColorRed}
	if len(got.Items) != 1 || got.Items[0] != want {
		t.Fatalf("got items %+v, want [%+v]", got.Items, want)
	}
}
