import test from "node:test";
import assert from "node:assert/strict";
import { mergeSchema } from "./filebroMerge.js";

const original = "\uFEFF// keep\r\nTable users {\r\n  id int [pk]\r\n}\r\n";
const baseline = "Table users [headercolor: #175e7a] {\n\tid int [ pk ]\n}";

test("no edit preserves BOM, comments, formatting and CRLF", () => {
  assert.equal(mergeSchema(original, baseline, baseline), original);
});

test("rename keeps unrelated source byte-for-byte", () => {
  assert.equal(mergeSchema(original, baseline, baseline.replace("id int", "key int")), original.replace("id int", "key int"));
});

test("overlapping edits leave the source unresolved", () => {
  assert.throws(() => mergeSchema("Table other {}", "Table users {}", "Table people {}"), /overlaps/);
});
