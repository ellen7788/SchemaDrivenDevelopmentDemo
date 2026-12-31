package handler

import (
	"context"

	"github.com/ellen7788/SchemaDrivenDevelopmentDemo/internal/api"
)

func (h *Handler) InventoryList(_ context.Context, params api.InventoryListParams) (*api.InventoryList, error) {
	if id, ok := params.WarehouseId.Get(); ok && id != sampleWarehouseID {
		return &api.InventoryList{Items: []api.InventoryItem{}}, nil
	}
	return &api.InventoryList{Items: []api.InventoryItem{
		{WarehouseId: sampleWarehouseID, WidgetId: sampleWidgetID, Quantity: 12},
	}}, nil
}
