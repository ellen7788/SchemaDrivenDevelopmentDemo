import "@typespec/http";

using Http;
@service(#{ title: "Widget Service" })
namespace DemoService;

@format("uuid")
scalar WidgetId extends string;

model Widget {
  id: WidgetId;
  @minValue(1)
  weight: int32;
  color: "red" | "blue";
}

model WidgetList {
  items: Widget[];
}

@error
model Error {
  code: int32;
  message: string;
}

model AnalyzeResult {
  id: WidgetId;
  analysis: string;
}

@route("/widgets")
@tag("Widgets")
interface Widgets {
  /** List widgets */
  @get list(): WidgetList | Error;
  /** Read widgets */
  @get read(@path id: WidgetId): Widget | Error;
  /** Create a widget */
  @post create(@body body: Widget): Widget | Error;
  /** Update a widget */
  @patch update(@path id: WidgetId, @body body: MergePatchUpdate<Widget>): Widget | Error;
  /** Delete a widget */
  @delete delete(@path id: WidgetId): void | Error;

  /** Analyze a widget */
  @route("{id}/analyze") @post analyze(@path id: WidgetId): AnalyzeResult | Error;
}
