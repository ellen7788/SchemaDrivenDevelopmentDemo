import "@typespec/http";

using Http;
namespace DemoService;

@format("uuid")
scalar WarehouseId extends string;

model Warehouse {
  id: WarehouseId;
  name: string;
}

model WarehouseList {
  items: Warehouse[];
}

@route("/warehouses")
@tag("Warehouses")
interface Warehouses {
  /** List warehouses. */
  @get list(): WarehouseList | Error;
}
