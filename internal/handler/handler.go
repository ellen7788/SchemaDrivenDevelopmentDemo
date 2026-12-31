package handler

import (
	"context"
	"net/http"

	"github.com/google/uuid"
	"github.com/ogen-go/ogen/ogenerrors"

	"github.com/ellen7788/SchemaDrivenDevelopmentDemo/internal/api"
)

var sampleWidgetID = api.WidgetId(uuid.MustParse("550e8400-e29b-41d4-a716-446655440000"))

type Handler struct {
	api.UnimplementedHandler
}

func (h *Handler) WidgetsList(ctx context.Context) (*api.WidgetList, error) {
	return &api.WidgetList{
		Items: []api.Widget{
			{ID: sampleWidgetID, Weight: 100, Color: api.WidgetColorRed},
		},
	}, nil
}

func (h *Handler) NewError(_ context.Context, err error) *api.ErrorStatusCode {
	status := ogenerrors.ErrorCode(err)
	return &api.ErrorStatusCode{
		StatusCode: status,
		Response: api.Error{
			Code:    int32(status),
			Message: http.StatusText(status),
		},
	}
}
