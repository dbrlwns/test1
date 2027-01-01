// 실행: node --test desktop/drop.test.mjs
import assert from "node:assert/strict";
import { execFileSync } from "node:child_process";
import { existsSync } from "node:fs";
import test from "node:test";
import { written } from "./frontend/drop.js";

const tricky = ["/tmp/a b.png", "/tmp/$(touch x)`id`;&|<>*?[]{}()!#~^\"'\\.txt", "/tmp/한글 파일.md", "/tmp/화면 2.05.11\u202fPM.png"];

test("셸은 놓은 경로를 그대로 읽는다", { skip: !existsSync("/bin/zsh") }, () => {
  const { text } = written(tricky, false);
  const read = execFileSync("/bin/zsh", ["-fc", `setopt extendedglob; print -rN -- ${text}`], { encoding: "utf8" });
  assert.deepEqual(read.split("\0").slice(0, -1), tricky);
});

test("터미널 앱처럼 적는다", () => {
  assert.equal(written(["/Users/me/my file.png", "/tmp/a.txt"], false).text, "/Users/me/my\\ file.png /tmp/a.txt ");
  assert.equal(written(["/tmp/한글".normalize("NFD")], false).text, "/tmp/한글 ");
});

test("PowerShell에서는 따옴표로 감싼다", () => {
  assert.equal(written(["C:\\Users\\나\\a.png", "C:\\my file.png", "C:\\it's ’$x.txt"], true).text, "C:\\Users\\나\\a.png 'C:\\my file.png' 'C:\\it''s ’’$x.txt' ");
});

test("제어 문자가 든 이름은 넣지 않는다", () => {
  assert.deepEqual(written(["/tmp/a\x1b[201~\rrm -rf x", "/tmp/a\nb", "/tmp/ok"], false), { text: "/tmp/ok ", skipped: 2 });
});
