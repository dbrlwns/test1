# 이 프로그램이 띄운 PowerShell이 사용자의 설정(프로필) 다음에 읽는 글. 사용자의 설정 파일은 고치지 않는다.
# 파일로 실행하지 않고 -Command로 통째로 넘긴다. 윈도우는 처음에 스크립트 파일의 실행을 막아 두기 때문이다.

# claude를 입력하면, 생긴 일을 알려 주는 설정을 더해서 실행한다. 사용자가 만들어 둔 같은 이름의 함수나 별명이 있으면 건드리지 않는다.
if (-not (Get-Command claude -CommandType Function, Alias -ErrorAction Ignore)) {
  function global:claude {
    $program = Get-Command claude -CommandType Application, ExternalScript -ErrorAction Ignore | Select-Object -First 1
    if (-not $program) { Write-Error 'claude를 찾지 못했어요. Claude Code가 깔려 있는지 확인해 주세요.'; return }
    $settings = @('--settings', $env:EXGO_CLAUDE)
    if ($args | Where-Object { $_ -is [string] -and $_ -match '^--settings(=|$)' }) { $settings = @() } # 두 번 넘기면 앞의 것이 무시된다
    try {
      if ($MyInvocation.ExpectingInput) { $input | & $program @settings @args } else { & $program @settings @args }
    } finally {
      # Claude가 갑자기 죽어도 표시가 남지 않게, 꺼졌다고 알린다. 창이 없는 프로그램이라 Out-Null이 있어야 끝날 때까지 기다린다.
      $code = $global:LASTEXITCODE
      '{"hook_event_name":"SessionEnd"}' | & $env:EXGO_HOOK hook (Split-Path $env:EXGO_CLAUDE) | Out-Null
      $global:LASTEXITCODE = $code
    }
  }
}
