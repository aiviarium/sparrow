// A log whose progress can arrive without a line, served over the test hub.
import type { ViewJson } from "../../../../go/cmd/sparrow/shell/view.js";

const uint = { type: "integer", minimum: 0 };
const text = { type: "string" };
function struct(properties: Record<string, unknown>, required = Object.keys(properties)) {
  return { type: "object", properties, required, "x-sparrow-tags": Object.fromEntries(Object.keys(properties).map((k, i) => [k, i])) };
}
export const path = "/sparrow/call/acme.work/events";
export const doc = {
  tags: [{ name: "acme.work", "x-sparrow-title": "Work" }],
  paths: {
    [path]: {
      post: {
        operationId: "acme.work/events", tags: ["acme.work"], "x-sparrow-method": 8, "x-sparrow-effect": "read",
        requestBody: { content: { "application/json": { schema: struct({ id: text, since: uint }, ["id"]) } } },
        responses: { 200: { content: { "application/x-ndjson": { schema: struct({ row: struct({ seq: uint, line: text }), done: uint, total: uint, note: text }, []) } } } },
      },
    },
  },
};
export const row = (seq: number) => ({ row: { seq, line: "step " + seq } });

export const work = (id: string): ViewJson => ({
  body: [{ collection: {
    layout: "log", call: { method: 8, set: [{ to: [0], from: { value: { text: id } } }] }, path: [0], key: [0],
    item: { title: [1] }, follow: { after: [1], done: [1], total: [2], note: [3] },
  } }],
});
