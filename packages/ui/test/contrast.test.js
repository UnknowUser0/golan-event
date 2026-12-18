// Guards WCAG AA (4.5:1 for normal text) for every text/background pair the
// tokens promise, in light and dark. Run: npm test (in packages/ui)
import { test } from "node:test";
import assert from "node:assert/strict";
import { readFileSync } from "node:fs";

const css = readFileSync(new URL("../src/tokens.css", import.meta.url), "utf8");
const [lightCss, darkCss] = css.split("@media all");

// Last literal hex wins; var(--x) is resolved against the same block, then light.
function resolve(block, name, depth = 0) {
  const m = [...block.matchAll(new RegExp(`--${name}:\\s*([^;]+);`, "g"))].pop();
  if (!m) return depth === 0 && block !== lightCss ? resolve(lightCss, name, 1) : null;
  const v = m[1].trim();
  const ref = v.match(/^var\(--([\w-]+)\)$/);
  return ref ? resolve(block, ref[1]) ?? resolve(lightCss, ref[1]) : v;
}

function luminance(hex) {
  const n = hex.replace("#", "");
  const [r, g, b] = [0, 2, 4].map((i) => {
    const c = parseInt(n.slice(i, i + 2), 16) / 255;
    return c <= 0.03928 ? c / 12.92 : ((c + 0.055) / 1.055) ** 2.4;
  });
  return 0.2126 * r + 0.7152 * g + 0.0722 * b;
}

export function contrast(a, b) {
  const [hi, lo] = [luminance(a), luminance(b)].sort((x, y) => y - x);
  return (hi + 0.05) / (lo + 0.05);
}

const pairs = [
  ["color-text", "color-bg"],
  ["color-text", "color-surface"],
  ["color-text-strong", "color-surface"],
  ["color-text-muted", "color-surface"],
  ["color-text-muted", "color-bg"],
  ["color-on-primary", "color-primary"],
  ["color-on-primary-soft", "color-primary-soft"],
  ["color-good-text", "color-good-bg"],
  ["color-urgent-text", "color-urgent-bg"],
  ["color-ok-text", "color-ok-bg"],
  ["color-on-hero", "color-hero"],
  ["color-on-hero-muted", "color-hero"],
  ["color-link", "color-surface"],
  ["color-link", "color-bg"],
];

test("contrast() matches known WCAG values", () => {
  assert.equal(Math.round(contrast("#000000", "#ffffff")), 21);
  assert.equal(contrast("#777777", "#777777"), 1);
});

for (const [theme, block] of [["light", lightCss], ["dark", darkCss]]) {
  for (const [fg, bg] of pairs) {
    test(`${theme}: ${fg} on ${bg} passes AA`, () => {
      const f = resolve(block, fg);
      const b = resolve(block, bg);
      assert.ok(f && b, `unresolved token ${fg} or ${bg}`);
      const ratio = contrast(f, b);
      assert.ok(ratio >= 4.5, `${f} on ${b} = ${ratio.toFixed(2)}:1`);
    });
  }
}
