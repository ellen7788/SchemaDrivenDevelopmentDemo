package handler

import (
	"context"

	"github.com/ellen7788/SchemaDrivenDevelopmentDemo/internal/api"
)

type Handler struct {
	api.UnimplementedHandler
}

func (h *Handler) WidgetsList(ctx context.Context) (*api.WidgetList, error) {
	return &api.WidgetList{
		Items: []api.Widget{
			{ID: "1", Weight: 100, Color: api.WidgetColorRed},
		},
	}, nil
}
