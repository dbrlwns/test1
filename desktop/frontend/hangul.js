// 맥의 웹 화면(WebKit)에서 한글을 제대로 입력하게 한다.
//
// 다른 브라우저는 글자를 조합하는 동안 composition 신호를 보내는데, WebKit은 맥의 한글 입력기에서 보내지 않는다.
// 첫 낱자를 insertText로 넣고, 그 글자를 insertReplacementText로 계속 바꾼다. xterm.js 6.0.0은 insertText만
// 알아들어서 "안녕"이 "ㅇㄴ"으로 들어간다(https://github.com/xtermjs/xterm.js/issues/6284).
//
// 그래서 조합 중인 글자를 여기에 붙잡아 뒀다가, 다음 글자로 넘어갈 때 셸에 보낸다.
// 신호를 xterm.js보다 먼저 받아야 하고, true를 돌려준 신호는 xterm.js에 넘기지 않아야 한다.

const isHangul = (text) => /^[\u1100-\u11ff\u3130-\u318f\uac00-\ud7a3]+$/.test(text ?? "");
const modifiers = new Set(["Shift", "Control", "Alt", "Meta", "CapsLock"]);

export class Hangul {
  // send는 다 만든 글자를 셸에 보내고, show는 조합 중인 글자를 보여 준다. 없으면 빈 글자를 준다.
  constructor(send, show) {
    this.send = send;
    this.show = show;
    this.typing = "";
    this.pressed = false;
  }

  // keypress는 xterm.js가 스스로 보낸 글자를 알아 둔다. 입력기를 거친 글자에는 keypress가 오지 않는다.
  keypress() {
    this.pressed = true;
    return false;
  }

  // input은 글자가 바뀌었다는 신호(InputEvent)를 받는다.
  input(event) {
    if (event.isComposing) return false; // 일본어나 중국어 입력기는 xterm.js가 처리한다
    switch (event.inputType) {
      case "insertText":
        this.finish();
        if (this.pressed) { // 영어로 친 글자
          this.pressed = false;
          return false;
        }
        // 한글 상태에서 친 숫자와 빈칸도 여기로 온다. xterm.js는 앞 키에서 손을 떼기 전에 온 글자를 버려서,
        // 빨리 치면 사라진다. 그래서 여기서 보낸다.
        if (isHangul(event.data)) this.change(event.data);
        else if (event.data) this.send(event.data);
        return true;
      case "insertReplacementText":
        if (!this.typing && !isHangul(event.data)) return false;
        this.change(event.data ?? "");
        return true;
      case "deleteContentBackward": // 조합 중인 글자의 마지막 낱자까지 지웠다
        if (!this.typing) return false;
        this.change("");
        return true;
    }
    return false;
  }

  // keydown은 키를 눌렀다는 신호를 받는다. 입력기가 쓴 키(229)는 글자가 바뀐 뒤에 온다.
  keydown(event) {
    if (event.isComposing) return false;
    this.pressed = false;
    if (event.keyCode === 229) return true;
    if (!modifiers.has(event.key)) this.finish(); // Shift는 ㄲ을 칠 때도 누른다
    return false;
  }

  // finish는 조합 중인 글자를 셸에 보낸다. Enter를 누르거나 다른 곳을 누를 때도 부른다.
  finish() {
    if (!this.typing) return;
    const text = this.typing;
    this.change("");
    this.send(text);
  }

  change(text) {
    this.typing = text;
    this.show(text);
  }
}
