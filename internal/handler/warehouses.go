package handler

import (
	"context"

	"github.com/google/uuid"

	"github.com/ellen7788/SchemaDrivenDevelopmentDemo/internal/api"
)

var sampleWarehouseID = api.WarehouseId(uuid.MustParse("da115c28-8183-4b32-98de-15a04a7610de"))

func (h *Handler) WarehousesList(context.Context) (*api.WarehouseList, error) {
	return &api.WarehouseList{Items: []api.Warehouse{
		{ID: sampleWarehouseID, Name: "Tokyo"},
	}}, nil
}
