// 칸에 끌어다 놓은 파일의 경로를 셸에 적을 모양으로 바꾼다.

// written은 경로들을 빈칸으로 이어 준다. 이름에 줄바꿈 같은 제어 문자가 든 파일은 뺀다. 붙여넣기가 거기서 끝난 것으로 보여 뒤의 글이 실행될 수 있다.
export function written(paths, windows) {
  const safe = paths.filter((path) => !/\p{Cc}/u.test(path));
  return { text: safe.map((path) => (windows ? powershell(path) : zsh(path)) + " ").join(""), skipped: paths.length - safe.length };
}

// 맥의 터미널 앱과 같은 모양이다. Claude Code도 이 모양의 경로를 알아보고 이미지를 붙인다.
// 맥은 이름의 한글을 자음과 모음으로 풀어서 줄 때가 있다. 합쳐도 같은 파일이 열린다.
const zsh = (path) => path.normalize("NFC").replace(/[\x20-\x7e]/g, (c) => (/[\w\-./@%+:,]/.test(c) ? c : `\\${c}`));

// PowerShell은 둥근 작은따옴표(‘ ’ ‚ ‛)도 작은따옴표로 본다. 두 번 적으면 글자가 된다.
const powershell = (path) => (/^[\w\-.:\\\p{L}]+$/u.test(path) ? path : `'${path.replace(/['‘’‚‛]/g, "$&$&")}'`);
