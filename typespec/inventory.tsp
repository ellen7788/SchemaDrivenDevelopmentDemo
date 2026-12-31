import "@typespec/http";

using Http;
namespace DemoService;

model InventoryItem {
  warehouseId: WarehouseId;
  widgetId: WidgetId;
  @minValue(0)
  quantity: int32;
}

model InventoryList {
  items: InventoryItem[];
}

@route("/inventory")
@tag("Inventory")
interface Inventory {
  /** List stock levels, optionally filtered by warehouse. */
  @get list(@query warehouseId?: WarehouseId): InventoryList | Error;
}
