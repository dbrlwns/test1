// 실행: node --test desktop/hangul.test.mjs
import assert from "node:assert/strict";
import test from "node:test";
import { Hangul } from "./frontend/hangul.js";

// 신호를 차례로 넣고, 셸에 간 글자를 돌려준다. xterm.js가 처리할 키는 이름을 <>로 감싸서 적는다.
function type(...signals) {
  const sent = [];
  const hangul = new Hangul((text) => sent.push(text), () => {});
  const all = { insert: "insertText", change: "insertReplacementText", remove: "deleteContentBackward" };
  for (const [kind, value] of signals) {
    if (kind === "key") {
      const event = value === "ime" ? { key: "ㅇ", keyCode: 229 } : { key: value, keyCode: 13 };
      if (!hangul.keydown(event) && value !== "ime" && value !== "Shift") sent.push(`<${value}>`);
    } else if (kind === "press") hangul.keypress();
    else if (!hangul.input({ inputType: all[kind], data: value ?? null, isComposing: false })) {
      sent.push(`(${value})`);
    }
  }
  return { sent, typing: hangul.typing };
}
const ime = ["key", "ime"];

test("Safari 26.2에서 안녕하세요와 Enter를 쳤을 때의 신호", () => {
  const { sent } = type(
    ["insert", "ㅇ"], ime, ["change", "아"], ime, ["change", "안"], ime, ["change", "안"],
    ["insert", "ㄴ"], ime, ["change", "녀"], ime, ["change", "녕"], ime, ["change", "녕"],
    ["insert", "ㅎ"], ime, ["change", "하"], ime, ["change", "핫"], ime, ["change", "하"],
    ["insert", "세"], ime, ["change", "셍"], ime, ["change", "세"],
    ["insert", "요"], ime, ["change", "요"], ["key", "Enter"],
  );
  assert.deepEqual(sent, ["안", "녕", "하", "세", "요", "<Enter>"]);
});

test("Shift를 눌러도 조합이 끊기지 않는다", () => {
  const { sent } = type(["insert", "ㅎ"], ime, ["change", "해"], ime, ["key", "Shift"], ["change", "했"], ime, ["key", "Enter"]);
  assert.deepEqual(sent, ["했", "<Enter>"]);
});

test("조합 중인 글자를 모두 지우면 아무것도 보내지 않는다", () => {
  const { sent, typing } = type(["insert", "ㅎ"], ime, ["change", "하"], ime, ["change", "ㅎ"], ime, ["remove"], ime);
  assert.deepEqual([sent, typing], [[], ""]);
});

test("한글 상태에서 친 숫자와 빈칸은 앞의 한글 뒤에 한 번씩 간다", () => {
  const { sent } = type(["insert", "ㄱ"], ime, ["change", "가"], ime, ["insert", "1"], ime, ["insert", " "], ime, ["insert", "나"], ["key", "Enter"]);
  assert.deepEqual(sent, ["가", "1", " ", "나", "<Enter>"]);
});

test("영어로 친 글자는 xterm.js가 보내므로 또 보내지 않는다", () => {
  const { sent } = type(["insert", "가"], ime, ["key", "a"], ["press"], ["insert", "a"]);
  assert.deepEqual(sent, ["가", "<a>", "(a)"]); // (a)는 xterm.js가 보고 버린다
});

test("composition 신호를 보내는 입력기는 건드리지 않는다", () => {
  const hangul = new Hangul(assert.fail, assert.fail);
  assert.equal(hangul.input({ inputType: "insertText", data: "한", isComposing: true }), false);
  assert.equal(hangul.keydown({ key: "Process", keyCode: 229, isComposing: true }), false);
});
