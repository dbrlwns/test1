// 윈도우의 단축키. 맥에서는 메뉴(desktop/main.go의 menu)가 단축키를 받고, 이 파일은 아무 일도 하지 않는다.
//
// 윈도우에서 메뉴를 쓰지 않는 까닭: Wails 3.2.0의 윈도우판은 / [ ] = - , 와 Enter가 든 메뉴 단축키를 알아듣지 못한다.
// Ctrl과 글자만 누르는 단축키는 만들지 않는다. Ctrl+C나 Ctrl+D처럼 셸이 쓰는 키다.

export const windows = navigator.userAgent.includes("Windows");

// 맥의 단축키, 윈도우의 단축키, 하는 일(app.js의 commands나 서버의 desk.do). 하는 일이 비어 있으면 다른 곳에서 처리한다.
export const keys = [
  ["⌘T", "Ctrl+Shift+T", "newTab"],
  ["⌘D", "Ctrl+Shift+D", "split"],
  ["⇧⌘D", "Ctrl+Alt+D", "turn"],
  ["⌘W", "Ctrl+Shift+W", "close"],
  ["⇧⌘P", "Ctrl+Alt+P", "secret"],
  ["⌘F", "Ctrl+Shift+F", "history"],
  ["⇧⌘⏎", "Ctrl+Shift+Enter", "zoom"],
  ["⌘+", "Ctrl+=", "bigger"],
  ["⌘-", "Ctrl+-", "smaller"],
  ["⌘0", "Ctrl+0", "normal"],
  ["⌘,", "Ctrl+,", "settings"],
  ["⌘/", "Ctrl+Shift+/", "guide"],
  ["⌘]", "Ctrl+Shift+]", "nextPane"],
  ["⌘[", "Ctrl+Shift+[", "previousPane"],
  ...Array.from({ length: 9 }, (_, i) => [`⌘${i + 1}`, `Ctrl+${i + 1}`, `tab${i + 1}`]),
  ["⌘Q", "Alt+F4", ""], // 윈도우가 처리한다
  ["⌘⌫", "Ctrl+Shift+Backspace", ""], // history.js가 처리한다
  ["⇧⏎", "Shift+Enter", ""], // terminal.js가 처리한다
  ["⌘", "Ctrl", ""], // 주소를 누를 때
];

const names = { Equal: "=", Minus: "-", Comma: ",", Slash: "/", BracketLeft: "[", BracketRight: "]" };

// pressed는 누른 키를 표에 적은 모양으로 바꾼다. 한글 입력 상태에서도 되도록 글자가 아니라 키의 자리(code)를 본다.
export function pressed(event) {
  const code = event.code ?? ""; // 글꼴 목록에서 고르면 크로미움이 code 없는 신호를 보낸다
  const key = names[code] ?? code.replace(/^(Key|Digit)/, "");
  return [event.ctrlKey && "Ctrl", event.altKey && "Alt", event.shiftKey && "Shift", event.metaKey && "Win", key].filter(Boolean).join("+");
}

// commandOf는 누른 키가 시키는 일이다. 단축키가 아니면 비어 있다.
export function commandOf(event) {
  const now = pressed(event);
  return keys.find(([, key]) => key === now)?.[2] ?? "";
}

const byMac = new Map(keys.map(([mac, key]) => [mac, key]));
const longest = [...byMac.keys()].sort((a, b) => b.length - a.length).map((key) => key.replace(/[+\-\[\]/]/g, "\\$&"));
const written = new RegExp(longest.join("|"), "g");

// translate는 글에 적힌 맥의 단축키를 윈도우의 것으로 바꾼다.
export const translate = (text) => text.replace(written, (key) => byMac.get(key));

// label은 화면에 보여 줄 글이다. 맥에서는 그대로 둔다.
export const label = (text) => (windows ? translate(text) : text);
