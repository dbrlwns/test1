// 글꼴, 커서, 색처럼 보이는 것. 이 컴퓨터에만 저장한다. 고르는 창은 settings.js에 있다.
const saved = JSON.parse(localStorage.getItem("look") ?? "{}");
// 탭의 글자 크기를 따로 정하기 전에는 터미널의 글자를 따라 커졌다. 그때 쓰던 사람에게는 보던 크기로 시작한다.
const limitTab = (size) => Math.min(Math.max(Math.round(size) || 13, 10), 18); // 더 크면 탭 줄의 높이를 넘는다
export const choice = { font: "", fontSize: 13, tabSize: limitTab(Math.max(saved.fontSize ?? 13, 13)), lineHeight: 1.15, cursor: "block", blink: true, theme: "system", padding: "normal", ...saved };

const dark = {
  background: "#18191c", foreground: "#e6e4df", cursor: "#e6e4df", cursorAccent: "#18191c", selectionBackground: "#3d5573",
  black: "#2a2c31", red: "#e07a6d", green: "#84b98f", yellow: "#e3a857", blue: "#7fa6d9", magenta: "#bd93c7", cyan: "#79b8b8", white: "#d0cec8",
  brightBlack: "#6d6f77", brightRed: "#ef968a", brightGreen: "#a0d1aa", brightYellow: "#f2c27e", brightBlue: "#a0c1ec", brightMagenta: "#d3afdc", brightCyan: "#98d1d1", brightWhite: "#f7f5f0",
};
const light = {
  background: "#fcfbf8", foreground: "#25272b", cursor: "#25272b", cursorAccent: "#fcfbf8", selectionBackground: "#c4d7ee",
  black: "#25272b", red: "#b83d2e", green: "#33794a", yellow: "#96600c", blue: "#2f659f", magenta: "#864a96", cyan: "#1f7477", white: "#8a8c92",
  brightBlack: "#6d6f76", brightRed: "#cc4f3f", brightGreen: "#3f8d58", brightYellow: "#ab7114", brightBlue: "#3c77b6", brightMagenta: "#9b5dab", brightCyan: "#2b878a", brightWhite: "#55575d",
};
const system = matchMedia("(prefers-color-scheme: light)");
const themeName = () => (choice.theme === "system" ? (system.matches ? "light" : "dark") : choice.theme);

// look은 xterm.js에 넘길 설정이다.
export function look() {
  const font = choice.font.trim().replaceAll('"', "");
  return { // 고른 글꼴에 없는 글자는 뒤의 글꼴에서 찾는다. 프롬프트의 아이콘(자물쇠, 폴더, 구분 기호)은 Nerd Font에만 있다
    fontFamily: `${font ? `"${font}", ` : ""}ui-monospace, Menlo, "Cascadia Mono", Consolas, "Symbols Nerd Font Mono", "MesloLGS NF", "Apple SD Gothic Neo", "Malgun Gothic", monospace`,
    fontSize: choice.fontSize, lineHeight: choice.lineHeight,
    cursorStyle: choice.cursor, cursorBlink: choice.blink,
    theme: themeName() === "light" ? light : dark,
    minimumContrastRatio: themeName() === "light" ? 4.5 : 1, // 어두운 화면에 맞춘 색을 쓰는 프로그램도 읽을 수 있게
  };
}

// change는 고른 것을 저장하고 적용한다.
export function change(values) {
  Object.assign(choice, values);
  choice.fontSize = Math.min(Math.max(Math.round(choice.fontSize) || 13, 8), 32);
  choice.tabSize = limitTab(choice.tabSize);
  choice.lineHeight = Math.min(Math.max(Number(choice.lineHeight) || 1.15, 1), 2);
  localStorage.setItem("look", JSON.stringify(choice));
  apply();
}

let applied = () => {};
export function onChange(handler) {
  applied = handler;
  system.addEventListener("change", apply);
  window.addEventListener("resize", dress);
  dress();
}

function apply() {
  dress();
  applied();
}

// dress는 터미널이 아닌 곳(기록, 안내, 설정)의 색과 크기를 맞춘다. 탭 줄의 글자 크기는 따로 고른다. 크기는 style.css가 --scale로 정한다.
// 터미널의 글자를 줄여도 원래보다 작아지지 않고, 아주 키워도 기록의 목록과 내용이 창에 나란히 들어가는 만큼만 커진다.
function dress() {
  const root = document.documentElement;
  root.dataset.theme = themeName();
  root.dataset.padding = choice.padding;
  root.style.setProperty("--tab-size", `${choice.tabSize}px`);
  root.style.setProperty("--scale", Math.max(Math.min(choice.fontSize / 13, innerWidth / 640, innerHeight / 420), 1));
}
