import { test } from "node:test";
import assert from "node:assert/strict";
import { sanitize } from "../src/inputs.ts";

test("phone keeps digits and a leading +, max 16", () => {
  assert.equal(sanitize("phone", "+62 812-3456 7890"), "+6281234567890");
  assert.equal(sanitize("phone", "0812+34"), "081234");
  assert.equal(sanitize("phone", "1".repeat(30)).length, 16);
});
test("digits and money drop letters and cap length", () => {
  assert.equal(sanitize("digits", "12ab34-5"), "12345");
  assert.equal(sanitize("money", "Rp 50.000"), "50000");
  assert.equal(sanitize("digits", "123456", 4), "1234");
});
test("percent allows a single separator", () => {
  assert.equal(sanitize("percent", "2,5,5%"), "2,55");
  assert.equal(sanitize("percent", "abc"), "");
});
test("name keeps letters incl. accents, drops digits and symbols", () => {
  assert.equal(sanitize("name", "Rina Ö'Brien 3!"), "Rina Ö'Brien ");
});
test("code uppercases, slug lowercases", () => {
  assert.equal(sanitize("code", "hemat-10 !"), "HEMAT-10");
  assert.equal(sanitize("slug", "Konser Rock_1"), "konserrock1");
});
test("unknown kind only truncates", () => {
  assert.equal(sanitize("x", "a".repeat(300)).length, 200);
});
