package handler_test

import (
	"slices"
	"testing"

	"github.com/ellen7788/SchemaDrivenDevelopmentDemo/internal/api"
	"github.com/ellen7788/SchemaDrivenDevelopmentDemo/internal/handler"
)

func TestWidgetsList(t *testing.T) {
	t.Parallel()

	h := &handler.Handler{}
	got, err := h.WidgetsList(t.Context())
	if err != nil {
		t.Fatalf("WidgetsList() error: %v", err)
	}
	if got == nil {
		t.Fatal("WidgetsList() returned a nil list")
	}

	want := []api.Widget{{ID: "1", Weight: 100, Color: api.WidgetColorRed}}
	if !slices.Equal(got.Items, want) {
		t.Errorf("WidgetsList().Items = %+v, want %+v", got.Items, want)
	}
}
