// 칸 하나의 터미널 화면. 셸의 출력을 xterm.js로 그리고, 누른 키와 크기를 서버에 보낸다.
import { Terminal } from "./xterm/xterm.mjs";
import { FitAddon } from "./xterm/addon-fit.mjs";
import { Unicode11Addon } from "./xterm/addon-unicode11.mjs";
import { WebLinksAddon } from "./xterm/addon-web-links.mjs";
import { send } from "./bridge.js";
import { Hangul } from "./hangul.js";
import { pressed, windows } from "./keys.js";
import { look } from "./look.js";

// 크기를 바꾸는 간격. 구분선을 끄는 동안 셸이 프롬프트를 다시 그릴 틈을 준다.
const resizeRest = 100;

export class Pane {
  constructor(key) {
    this.key = key;
    this.element = document.createElement("div");
    this.element.className = "pane";
    this.badges = document.createElement("div");
    this.badges.className = "badges";
    this.screen = document.createElement("div");
    this.screen.className = "screen";
    this.element.append(this.screen, this.badges);

    this.terminal = new Terminal({
      ...look(), allowProposedApi: true, scrollback: 10000, cursorBlink: true, macOptionClickForcesSelection: true,
    });
    this.fitter = new FitAddon();
    this.terminal.loadAddon(this.fitter);
    this.terminal.loadAddon(new Unicode11Addon());
    this.terminal.unicode.activeVersion = "11";
    this.terminal.loadAddon(new WebLinksAddon((event, url) => (windows ? event.ctrlKey : event.metaKey) && send("open", { text: url })));
    this.waiting = new Set(); // 아직 다 그리지 못한 출력. 칸이 먼저 닫히면 끝난 것으로 친다
  }

  // open은 화면에 붙은 다음에 부른다. 그 전에는 글자 크기를 잴 수 없다.
  open() {
    const { terminal } = this;
    terminal.open(this.screen);
    if (!windows) this.typeHangul(); // 윈도우의 웹 화면(크로미움)은 한글 입력을 제대로 알려 줘서 xterm.js가 처리한다
    this.screen.addEventListener("keydown", (event) => this.shortcut(event) && event.stopImmediatePropagation(), true);
    leaveAnswersToServer(terminal);
    // WebKit은 빈칸 대신 모양만 같은 다른 글자(U+00A0)를 줄 때가 있다. 셸은 그것을 빈칸으로 보지 않는다.
    terminal.onData((text) => this.type(text === "\u00a0" ? " " : text));
    terminal.onBinary((text) => this.type(text));
    this.screen.addEventListener("mouseup", () => {
      const text = terminal.getSelection(); // 터미널 판처럼 끌면 바로 복사한다
      if (text.trim()) send("copy", { text });
    });
    this.watcher = new ResizeObserver(() => this.fitSoon());
    this.watcher.observe(this.screen);
    this.fit();
  }

  type(text) {
    send("input", { pane: this.key, text });
  }

  typeHangul() {
    const { terminal, screen } = this;
    const preview = document.createElement("span");
    preview.className = "typing";
    const hangul = new Hangul((text) => terminal.input(text), (text) => {
      preview.remove();
      if (!text) return;
      const grid = screen.querySelector(".xterm-screen"), cursor = terminal.buffer.active;
      const width = grid.clientWidth / terminal.cols, height = grid.clientHeight / terminal.rows;
      const { fontFamily, fontSize, theme } = terminal.options;
      preview.textContent = text;
      Object.assign(preview.style, {
        left: `${Math.min(cursor.cursorX, terminal.cols - 2) * width}px`, top: `${cursor.cursorY * height}px`, minWidth: `${2 * width}px`,
        lineHeight: `${height}px`, font: `${fontSize}px/${height}px ${fontFamily}`, background: theme.background, color: theme.foreground,
      });
      grid.append(preview);
    });
    // xterm.js보다 먼저 받으려고, 바깥 요소에서 내려가는 길(capture)에 듣는다.
    const first = (kind, handle) => screen.addEventListener(kind, (event) => {
      if (handle(event)) event.stopImmediatePropagation();
    }, true);
    first("input", (event) => hangul.input(event));
    first("keydown", (event) => hangul.keydown(event));
    first("keypress", () => hangul.keypress());
    first("mousedown", () => hangul.finish());
    screen.addEventListener("focusout", () => hangul.finish(), true);
  }

  // shortcut은 xterm.js에 맡기지 않을 키를 처리한다. Shift+Enter는 Claude에서 줄을 바꾸는 키다.
  shortcut(event) {
    // xterm.js는 Ctrl+V를 ^V로 바꿔 보내고 붙여넣기를 막는다. 넘기지 않으면 웹 화면이 붙여 넣는다.
    if (windows && pressed(event) === "Ctrl+V") return true;
    if (event.key !== "Enter" || !event.shiftKey || event.metaKey || event.ctrlKey || event.altKey) return false;
    event.preventDefault();
    this.terminal.input("\x1b\r");
    return true;
  }

  // draw는 출력을 그린다. 다 그리면 끝나는 Promise를 돌려준다.
  draw({ fresh, data }) {
    if (fresh) this.terminal.reset();
    const bytes = Uint8Array.from(atob(data ?? ""), (c) => c.charCodeAt(0));
    return new Promise((done) => {
      this.waiting.add(done);
      this.terminal.write(bytes, () => { this.waiting.delete(done); done(); });
    });
  }

  fitSoon() {
    this.timer ??= setTimeout(() => { this.timer = undefined; this.fit(); }, resizeRest);
  }

  fit() {
    if (!this.screen.clientWidth || !this.screen.clientHeight) return; // 창이 아직 그려지지 않았다
    this.fitter.fit();
    const { cols, rows } = this.terminal;
    if (cols === this.cols && rows === this.rows) return;
    [this.cols, this.rows] = [cols, rows];
    send("size", { pane: this.key, cols, rows });
  }

  restyle() {
    Object.assign(this.terminal.options, look());
    this.fit();
  }

  close() {
    clearTimeout(this.timer);
    this.watcher?.disconnect();
    this.terminal.dispose();
    this.element.remove();
    for (const done of this.waiting) done();
  }
}

// 프로그램이 "커서가 어디 있어?"처럼 물으면 서버의 화면 표가 답한다. xterm.js까지 답하면 셸에 이상한 글자가 두 번 들어간다.
function leaveAnswersToServer({ parser }) {
  const ignore = () => true;
  for (const id of [
    { final: "c" }, { prefix: ">", final: "c" }, { prefix: "=", final: "c" }, { final: "n" }, { prefix: "?", final: "n" },
    { intermediates: "$", final: "p" }, { prefix: "?", intermediates: "$", final: "p" }, { prefix: ">", final: "q" }, { final: "t" },
  ]) parser.registerCsiHandler(id, ignore);
  parser.registerDcsHandler({ intermediates: "$", final: "q" }, ignore);
  for (const color of [4, 10, 11, 12]) parser.registerOscHandler(color, (text) => text.includes("?"));
}
