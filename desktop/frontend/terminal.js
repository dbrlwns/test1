// 칸 하나의 터미널 화면. 셸의 출력을 xterm.js로 그리고, 누른 키와 크기를 서버에 보낸다.
import { Terminal } from "./xterm/xterm.mjs";
import { FitAddon } from "./xterm/addon-fit.mjs";
import { Unicode11Addon } from "./xterm/addon-unicode11.mjs";
import { WebLinksAddon } from "./xterm/addon-web-links.mjs";
import { WebglAddon } from "./xterm/addon-webgl.mjs";
import { send } from "./bridge.js";
import { written } from "./drop.js";
import { Hangul } from "./hangul.js";
import { pressed, windows } from "./keys.js";
import { look } from "./look.js";

// 크기를 바꾸는 간격. 구분선을 끄는 동안 셸이 프롬프트를 다시 그릴 틈을 준다.
const resizeRest = 100;

// 그래픽 카드로 그릴 수 있는지. 그래픽 카드가 없어서 CPU로 흉내 내는 컴퓨터에서는 오히려 느리므로 쓰지 않는다.
const graphics = (() => {
  const context = document.createElement("canvas").getContext("webgl2", { failIfMajorPerformanceCaveat: true });
  context?.getExtension("WEBGL_lose_context")?.loseContext(); // 쓸 수 있는 개수가 정해져 있어서 바로 돌려준다
  return Boolean(context);
})();

// xterm.js는 █나 ▛ 같은 글자를 칸의 8분의 1 단위로 나눠 네모로 그린다. 글자 크기에 따라 경계가 4.5픽셀 같은 자리에 걸리면
// 맞닿은 네모 사이로 배경이 한 줄 비친다. 모든 경계를 같은 방법으로 반올림해서 틈이 없게 한다.
if (graphics) {
  const { fillRect } = CanvasRenderingContext2D.prototype;
  CanvasRenderingContext2D.prototype.fillRect = function (x, y, width, height) {
    const left = Math.round(x), top = Math.round(y);
    fillRect.call(this, left, top, Math.max(Math.round(x + width) - left, 1), Math.max(Math.round(y + height) - top, 1));
  };
}

// 맥의 웹 화면(WebKit)은 페이지에 붙어 있지 않은 그림판에서 사용자가 설치한 글꼴을 찾지 못하고 기본 글꼴로 그린다.
// xterm.js와 ruler의 그림판이 그래서, 글꼴을 정하는 동안만 페이지에 붙인다.
// OffscreenCanvas는 붙일 수 없어서 감춘다. 그러면 xterm.js는 페이지에 글자를 놓고 너비를 잰다.
if (!windows) {
  window.OffscreenCanvas = undefined;
  const font = Object.getOwnPropertyDescriptor(CanvasRenderingContext2D.prototype, "font");
  Object.defineProperty(CanvasRenderingContext2D.prototype, "font", {
    ...font,
    set(value) {
      const loose = !this.canvas.parentNode;
      if (loose) document.body.append(this.canvas);
      font.set.call(this, value);
      if (loose) this.canvas.remove();
    },
  });
}

// 나눔고딕코딩 같은 글꼴은 ⇣나 … 같은 기호를 한글처럼 두 칸 너비로 그린다. 터미널은 한 칸으로 세어서 옆 글자와 겹친다.
// 그런 글자는 고른 글꼴(맨 앞의 것) 대신 그다음 글꼴로 그린다. 프롬프트의 아이콘은 원래 한 칸보다 넓게 그리는 것이라 그대로 둔다.
if (graphics) {
  let widths; // 글자가 몇 칸인지 아는 표. xterm.js가 쓰는 것과 같다
  new Unicode11Addon().activate({ unicode: { register: (table) => { widths = table; } } });
  const { fillText } = CanvasRenderingContext2D.prototype;
  CanvasRenderingContext2D.prototype.fillText = function (text, ...rest) {
    const { font } = this;
    const narrow = [...text].length === 1 && text > "\x7f" && !/\p{Co}/u.test(text) && widths.wcwidth(text.codePointAt(0)) === 1;
    const swap = narrow && this.measureText(text).width > this.measureText("W").width * 1.5;
    if (swap) this.font = font.replace(/px ("[^"]*"|[^,]*), /, "px ");
    fillText.call(this, text, ...rest);
    if (swap) this.font = font;
  };
}

const ruler = document.createElement("canvas").getContext("2d"); // 글자의 너비를 재는 데만 쓴다

export class Pane {
  constructor(key) {
    this.key = key;
    this.element = document.createElement("div");
    this.element.className = "pane";
    this.element.dataset.fileDropTarget = key; // 파일을 끌어다 놓을 수 있는 곳이다. Wails가 놓은 칸을 이것으로 알려 준다
    this.badges = document.createElement("div");
    this.badges.className = "badges";
    this.screen = document.createElement("div");
    this.screen.className = "screen";
    this.element.append(this.screen, this.badges);

    this.terminal = new Terminal({
      ...look(), allowProposedApi: true, scrollback: 10000, macOptionClickForcesSelection: true,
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
    this.steadyClicks();
    if (windows) this.copyForClaude();
    this.screen.addEventListener("mouseup", () => {
      const text = terminal.getSelection(); // 터미널 판처럼 끌면 바로 복사한다
      if (text.trim()) send("copy", { text: this.picked ? withoutMarks(text) : text });
    });
    this.watcher = new ResizeObserver(() => this.fitSoon());
    this.watcher.observe(this.screen);
    this.fit();
  }

  // show는 칸이 보이면 그래픽 카드로 그리고, 가려지면 그만둔다. 크로미움은 한 번에 16개쯤만 허락하는데 칸은 18개까지 열린다.
  // xterm.js가 █처럼 이어지는 글자를 글꼴 대신 직접 그려서, Claude의 몸이 줄마다 갈라지지 않는다.
  show(visible) {
    if (!graphics || visible === this.visible) return;
    this.visible = visible;
    if (visible && !this.plain) {
      this.painter = new WebglAddon();
      this.painter.onContextLoss(() => this.giveUp());
      try {
        this.terminal.loadAddon(this.painter);
      } catch {
        this.giveUp();
      }
    } else {
      this.painter?.dispose();
      this.painter = undefined;
    }
    this.space();
    if (visible) this.fit(); // 그리는 방법에 따라 글자의 너비가 조금 다르다
  }

  // giveUp은 그래픽 카드를 쓸 수 없게 됐을 때 원래 방식으로 돌아간다.
  giveUp() {
    this.plain = true;
    this.painter?.dispose();
    this.painter = undefined;
    this.space();
    this.fit();
  }

  // space는 글자의 너비를 맞춘다. 그래픽 카드로 그릴 때는 xterm.js가 7.5픽셀을 7로 내려서 글자가 붙어 보인다. 반올림한 너비가 되게 한다.
  space() {
    const { fontSize, fontFamily } = this.terminal.options;
    ruler.font = `${fontSize}px ${fontFamily}`;
    const width = ruler.measureText("W").width * devicePixelRatio;
    this.terminal.options.letterSpacing = this.painter ? Math.round(width) - Math.floor(width) : 0;
  }

  // wait은 Claude가 허락이나 대답을 기다리는지 적어 둔다.
  wait(waiting) {
    if (this.asking && !waiting) this.askedAt = performance.now();
    this.asking = waiting;
  }

  // choosing은 화면에 선택지가 떠 있을 만한지 알려 준다. 빗나간 자리를 눌러도 서버는 대답한 것으로 보므로, 조금 더 그렇다고 본다.
  choosing() {
    return this.asking || performance.now() - this.askedAt < 1500;
  }

  // steadyClicks는 누르는 동안 마우스가 살짝 밀려도 제자리에서 눌렀다 뗀 것으로 바꾼다. Claude Code(2.1.358)는 한 칸만
  // 밀려도 끌기로 봐서, 선택지를 눌러도 아무 일이 없다. slip보다 멀리 가면 정말 끄는 것이므로 그대로 넘긴다.
  // Shift나 맥의 ⌥를 누르고 끌면 xterm.js가 글자를 고르는 것이라 건드리지 않는다.
  steadyClicks() {
    const slip = 12;
    let start = null;
    this.screen.addEventListener("mousedown", (event) => { start = this.claude && event.button === 0 && !event.shiftKey && !event.altKey ? event : null; }, true);
    // xterm.js는 누른 뒤의 움직임을 document에서 듣는다. 그보다 먼저 받으려고 window에서 듣는다.
    const steady = (event) => {
      if (!start || !event.isTrusted) return;
      if (Math.hypot(event.clientX - start.clientX, event.clientY - start.clientY) > slip) { start = null; return; }
      event.stopImmediatePropagation();
      if (event.type !== "mouseup") return;
      const { clientX, clientY, screenX, screenY, detail } = start;
      start = null;
      event.target.dispatchEvent(new MouseEvent("mouseup", { bubbles: true, cancelable: true, view: window, detail, clientX, clientY, screenX, screenY, button: 0 }));
    };
    this.listening = new AbortController();
    for (const type of ["mousemove", "mouseup"]) window.addEventListener(type, steady, { capture: true, signal: this.listening.signal });
  }

  // copyForClaude는 Claude에서 두 번 누르면 단어를, 세 번 누르면 줄을 여기서 바로 복사한다. 윈도우의 Claude Code(2.1.358)는
  // 복사할 때마다 PowerShell을 새로 켜서, 빠르게 반복하면 버벅인다. 첫 번째 누르기와 끌기, 휠은 그대로 Claude가 받는다.
  copyForClaude() {
    const { terminal, screen } = this;
    screen.addEventListener("mousedown", (event) => {
      if (event.shiftKey) return; // 아래에서 다시 보낸 것이거나, 사용자가 직접 xterm.js로 고르는 것이다
      // 빠르게 반복하면 매번의 첫 번째 누르기가 Claude에게는 두 번 누르기로 보인다. 그래서 방금 복사했으면 첫 번째도 넘기지 않는다.
      const again = event.timeStamp - this.pickedAt < 700;
      this.picked = this.claude && event.button === 0 && (event.detail > 1 || again) && !this.choosing() && terminal.modes.mouseTrackingMode !== "none";
      if (!this.picked) return;
      this.pickedAt = event.timeStamp;
      event.stopImmediatePropagation();
      event.preventDefault();
      // Shift를 누른 것처럼 다시 보내면, xterm.js가 Claude에게 넘기지 않고 스스로 고른다.
      const { detail, clientX, clientY, screenX, screenY, button, buttons } = event;
      event.target.dispatchEvent(new MouseEvent("mousedown", { bubbles: true, cancelable: true, view: window, shiftKey: true, detail, clientX, clientY, screenX, screenY, button, buttons }));
    }, true);
    // 마우스가 움직였다고 Claude에게 알리면 xterm.js가 고른 표시를 지운다. 다음에 누를 때까지 알리지 않는다.
    screen.addEventListener("mousemove", (event) => {
      if (this.picked && !event.buttons && terminal.hasSelection()) event.stopImmediatePropagation();
    }, true);
  }

  // drop은 끌어다 놓은 파일의 경로를 붙여 넣는다. 넣지 못한 파일의 수를 돌려준다.
  drop(paths) {
    const { text, skipped } = written(paths, windows);
    if (text) this.terminal.paste(text);
    this.terminal.focus();
    return skipped;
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
    if (graphics && !this.visible && this.cols) return; // 가려진 칸은 보일 때 맞춘다. 지금 맞추면 보일 때 또 바뀐다
    this.fitter.fit();
    const { cols, rows } = this.terminal;
    if (cols === this.cols && rows === this.rows) return;
    [this.cols, this.rows] = [cols, rows];
    send("size", { pane: this.key, cols, rows });
  }

  restyle() {
    Object.assign(this.terminal.options, look());
    this.space();
    this.fit();
  }

  close() {
    clearTimeout(this.timer);
    this.watcher?.disconnect();
    this.listening?.abort();
    this.terminal.dispose();
    this.element.remove();
    for (const done of this.waiting) done();
  }
}

// withoutMarks는 Claude의 화면에서 고른 줄에서 글이 아닌 것을 뺀다. 줄 앞의 표시와, 오른쪽에 뜬 말풍선(│ … │)이다.
// 표의 줄도 │로 끝나므로, │로 시작하는 줄은 그대로 둔다.
export function withoutMarks(text) {
  return text.trim().replace(/^[●❯⎿✻] +/, "").replace(/^([^│╭╰├].*?) {4,}[│╭╰][^│╭╰]*[│╮╯]$/, "$1").trimEnd();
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
