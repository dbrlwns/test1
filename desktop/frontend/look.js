// 글꼴과 색. 이 맥에만 저장한다.
const saved = JSON.parse(localStorage.getItem("look") ?? "{}");
export const choice = { font: "", fontSize: 13, theme: "system", ...saved };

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
  return {
    fontFamily: `${font ? `"${font}", ` : ""}ui-monospace, Menlo, "Apple SD Gothic Neo", monospace`,
    fontSize: choice.fontSize, lineHeight: 1.15,
    theme: themeName() === "light" ? light : dark,
    minimumContrastRatio: themeName() === "light" ? 4.5 : 1, // 어두운 화면에 맞춘 색을 쓰는 프로그램도 읽을 수 있게
  };
}

// change는 고른 것을 저장하고 적용한다.
export function change(values) {
  Object.assign(choice, values);
  choice.fontSize = Math.min(Math.max(Math.round(choice.fontSize) || 13, 8), 32);
  localStorage.setItem("look", JSON.stringify(choice));
  apply();
}

let applied = () => {};
export function onChange(handler) {
  applied = handler;
  system.addEventListener("change", apply);
  document.documentElement.dataset.theme = themeName();
}

function apply() {
  document.documentElement.dataset.theme = themeName();
  applied();
}
