// 단축키 안내가 메뉴와 맞는지 확인한다. 메뉴에 단축키를 더하고 안내에 빠뜨리면 실패한다.
import assert from "node:assert/strict";
import { readFileSync } from "node:fs";
import test from "node:test";
import { commandOf, keys, translate } from "./frontend/keys.js";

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

test("메뉴에 있는 일은 모두 윈도우의 단축키로도 할 수 있다", () => {
  const menu = [...read("main.go").matchAll(/"(Cmd\+[^"%]+)", "(\w+)"/g)].map((m) => [symbols(m[1]), m[2]]);
  assert.ok(menu.length, "메뉴에서 단축키를 찾지 못했다");
  const known = new Set(keys.map(([mac, , command]) => `${mac} ${command}`));
  assert.deepEqual(menu.map((item) => item.join(" ")).filter((item) => !known.has(item)), []);
});

test("윈도우의 단축키는 서로 겹치지 않고, 셸이 쓰는 키를 가져가지 않는다", () => {
  const used = keys.map(([, key]) => key);
  assert.equal(new Set(used).size, used.length);
  assert.deepEqual(used.filter((key) => /^Ctrl\+[A-Z[\]/]$/.test(key)), []);
});

test("누른 키의 자리로 할 일을 찾는다", () => {
  const press = (code, ...held) => commandOf({ code, ctrlKey: held.includes("ctrl"), altKey: held.includes("alt"), shiftKey: held.includes("shift"), metaKey: false });
  assert.deepEqual(
    [press("KeyT", "ctrl", "shift"), press("Digit3", "ctrl"), press("Slash", "ctrl", "shift"), press("Enter", "ctrl", "shift"), press("Equal", "ctrl"), press("KeyD", "ctrl", "alt")],
    ["newTab", "tab3", "guide", "zoom", "bigger", "turn"],
  );
  assert.deepEqual([press("KeyC", "ctrl"), press("KeyD", "ctrl"), press("KeyT"), press("Enter", "shift"), press("ControlLeft", "ctrl")], ["", "", "", "", ""]);
  assert.equal(commandOf({}), ""); // 글꼴 목록에서 고를 때 오는 신호에는 code가 없다
});

test("글에 적힌 맥의 단축키를 빠짐없이 바꾼다", () => {
  assert.equal(translate("탭 ⌘3, 나누기 ⌘D, 크게 ⇧⌘⏎, 키우기 ⌘+, ⌘를 누른 채"), "탭 Ctrl+3, 나누기 Ctrl+Shift+D, 크게 Ctrl+Shift+Enter, 키우기 Ctrl+=, Ctrl를 누른 채");
  const guide = read("frontend/index.html");
  assert.doesNotMatch(translate(guide), /[⌘⇧]/);
});
