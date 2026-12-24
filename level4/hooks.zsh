# 이 프로그램이 띄운 zsh가 가장 먼저 읽는 파일. 사용자의 설정 파일은 고치지 않는다.

# 설정 폴더를 원래대로 되돌린다. 이 뒤로 zsh는 평소처럼 사용자의 설정을 읽는다.
if (( ${+MULTITERM_ZDOTDIR} )); then
  export ZDOTDIR=$MULTITERM_ZDOTDIR
else
  unset ZDOTDIR
fi
_multiterm_secret=$MULTITERM_SECRET
unset MULTITERM_ZDOTDIR MULTITERM_SECRET

_multiterm_encode() {
  print -rn -- "$1" | /usr/bin/base64 | /usr/bin/tr -d '\n'
}

# 명령이 시작되기 직전: 화면에는 안 보이는 표시로 명령과 폴더를 알린다.
# 뒤에 붙는 133;C는 "여기부터 출력"이라는 표준 표시다. 화면을 지우는 명령에도
# 남아 있도록, 빈 줄이 아니라 한 줄 위(명령을 입력한 줄)에 남긴다.
_multiterm_start() {
  emulate -L zsh
  [[ $1 == ' '* ]] && return # 빈칸으로 시작하는 명령은 기록하지 않는다
  _multiterm_running=1
  print -rn -- $'\e]7717;'"$_multiterm_secret;start;$(_multiterm_encode "$1");$(_multiterm_encode "$PWD")"$'\a\e[A\e]133;C\a\e[B' >/dev/tty
}

# 명령이 끝난 직후: 종료 코드를 알린다.
_multiterm_end() {
  local code=$?
  emulate -L zsh
  (( _multiterm_running )) || return
  _multiterm_running=0
  print -rn -- $'\e]7717;'"$_multiterm_secret;end;$code"$'\a' >/dev/tty
}

preexec_functions+=(_multiterm_start)
precmd_functions=(_multiterm_end $precmd_functions)

if [[ -r ${ZDOTDIR:-$HOME}/.zshenv ]]; then
  source ${ZDOTDIR:-$HOME}/.zshenv
fi
