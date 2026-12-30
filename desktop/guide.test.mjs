// 단축키 안내가 메뉴와 맞는지 확인한다. 메뉴에 단축키를 더하고 안내에 빠뜨리면 실패한다.
import assert from "node:assert/strict";
import { readFileSync } from "node:fs";
import test from "node:test";

const read = (path) => readFileSync(new URL(path, import.meta.url), "utf8");

// symbols는 메뉴의 "Cmd+Shift+d"를 안내에 적는 모양인 "⇧⌘D"로 바꾼다. 글자를 키우는 키는 =지만 흔히 +로 적는다.
function symbols(key) {
  const parts = key.split("+"), last = parts.pop();
  return (parts.includes("Shift") ? "⇧" : "") + "⌘" + ({ enter: "⏎", "=": "+" }[last] ?? last.toUpperCase());
}

test("메뉴의 모든 단축키가 안내에 있다", () => {
  const keys = [...read("main.go").matchAll(/"(Cmd\+[^"%]+)"/g)].map((m) => symbols(m[1]));
  assert.ok(keys.length, "메뉴에서 단축키를 찾지 못했다");
  const guide = read("frontend/index.html").match(/<section id="guide"[\s\S]*?<\/section>/)[0];
  const shown = new Set([...guide.matchAll(/<kbd>([^<]+)<\/kbd>/g)].map((m) => m[1]));
  assert.deepEqual(keys.filter((key) => !shown.has(key)), []);
});
