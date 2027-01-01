# 이 프로그램이 띄운 zsh가 가장 먼저 읽는 파일. 사용자의 설정 파일은 고치지 않는다.

# 설정 폴더를 원래대로 되돌린다. 이 뒤로 zsh는 평소처럼 사용자의 설정을 읽는다.
if (( ${+TTYL_ZDOTDIR} )); then
  export ZDOTDIR=$TTYL_ZDOTDIR
else
  unset ZDOTDIR
fi
_ttyl_secret=$TTYL_SECRET
_ttyl_claude=$TTYL_CLAUDE
unset TTYL_ZDOTDIR TTYL_SECRET TTYL_CLAUDE

_ttyl_encode() {
  print -rn -- "$1" | /usr/bin/base64 | /usr/bin/tr -d '\n'
}

# 명령이 시작되기 직전: 화면에는 안 보이는 표시로 명령과 폴더를 알린다.
# 뒤에 붙는 133;C는 "여기부터 출력"이라는 표준 표시다. 화면을 지우는 명령에도
# 남아 있도록, 빈 줄이 아니라 한 줄 위(명령을 입력한 줄)에 남긴다.
_ttyl_start() {
  emulate -L zsh
  [[ $1 == ' '* ]] && return # 빈칸으로 시작하는 명령은 기록하지 않는다
  [[ $1 == (exit|logout)(|' '*) ]] && return # 셸이 끝나서 끝났다고 알릴 수 없다. 남겨도 쓸 데가 없다
  _ttyl_running=1
  print -rn -- $'\e]7717;'"$_ttyl_secret;start;$(_ttyl_encode "$1");$(_ttyl_encode "$PWD")"$'\a\e[A\e]133;C\a\e[B' >/dev/tty
}

# 명령이 끝난 직후: 종료 코드를 알린다.
_ttyl_end() {
  local code=$?
  emulate -L zsh
  (( _ttyl_running )) || return
  _ttyl_running=0
  print -rn -- $'\e]7717;'"$_ttyl_secret;end;$code"$'\a' >/dev/tty
}

# claude를 입력하면, 나눈 대화를 알려 주는 설정을 더해서 실행한다. 사용자의 Claude 설정 파일은 고치지 않는다.
# 빈칸으로 시작했으면 명령처럼 대화도 기록하지 않는다.
claude() {
  if (( ! _ttyl_running )) || [[ ! -r $_ttyl_claude ]]; then
    command claude "$@"
  elif (( ${@[(I)--settings|--settings=*]} )); then # 설정을 두 번 넘기면 앞의 것이 무시된다
    [[ -t 2 ]] && print -u2 "ttyl: --settings를 직접 넘겨서, 이번 대화는 기록하지 않아요."
    command claude "$@"
  else
    command claude --settings "$_ttyl_claude" "$@"
  fi
}

preexec_functions+=(_ttyl_start)
precmd_functions=(_ttyl_end $precmd_functions)

if [[ -r ${ZDOTDIR:-$HOME}/.zshenv ]]; then
  source ${ZDOTDIR:-$HOME}/.zshenv
fi
