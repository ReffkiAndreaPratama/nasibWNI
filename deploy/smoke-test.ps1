<#
nasibWNI — Integration/E2E smoke test terhadap API yang berjalan.
Usage: .\deploy\smoke-test.ps1 -Api 'http://127.0.0.1:8081' -Password '<password admin lokal>'
       (atau set env NASIBWNI_SMOKE_PASSWORD — password tidak pernah di-hardcode di repo)
Menguji: health, auth, CRUD post/komentar, soal + generator, kategori/materi,
latihan, tryout + autosave + submit, pengumuman, preferensi notifikasi, lapor soal, audit log.
#>
param([string]$Api = 'http://127.0.0.1:8081', [string]$Email = 'admin@nasibwni.local', [string]$Password = $env:NASIBWNI_SMOKE_PASSWORD)
if (-not $Password) { throw 'Password admin wajib diisi via -Password atau env NASIBWNI_SMOKE_PASSWORD.' }
$ErrorActionPreference = 'Stop'
$jar = Join-Path $env:TEMP 'nasibwni-smoke-cookies.txt'
$f = Join-Path $env:TEMP 'nasibwni-smoke-body.json'
$pass = 0; $fail = 0

function Call($method, $path, $body, $expect = 200, $cookie = $true) {
  $a = @('-s', '-o', "$env:TEMP\nasibwni-smoke-out.json", '-w', '%{http_code}', '-X', $method)
  if ($cookie) { $a += @('-b', $jar) }
  if ($body) {
    [IO.File]::WriteAllText($f, $body)
    $a += @('-H', 'Content-Type: application/json', '--data-binary', "@$f")
  }
  $code = curl.exe @a "$Api$path"
  $out = Get-Content "$env:TEMP\nasibwni-smoke-out.json" -Raw -ErrorAction SilentlyContinue
  $script:last = $out
  if ([int]$code -eq $expect) { $script:pass++; Write-Host "  OK  $method $path ($code)" }
  else { $script:fail++; Write-Host "  FAIL $method $path ($code, expected $expect): $($out.Substring(0,[Math]::Min(160,$out.Length)))" }
  return $out
}

'== Health & Auth =='
Call GET '/api/v1/health' $null 200 $false | Out-Null
$body = '{"identifier":"' + $Email + '","password":"' + $Password + '"}'
[IO.File]::WriteAllText($f, $body)
curl.exe -s -c $jar -H 'Content-Type: application/json' --data-binary "@$f" "$Api/api/v1/auth/login" | Out-Null
if ($LASTEXITCODE -ne 0) { throw 'Login gagal' }
Call GET '/api/v1/auth/me' | Out-Null

'== Postingan & Komentar CRUD =='
$p = Call POST '/api/v1/posts' '{"body":"Smoke test #nasibWNI #SKD"}' 201
$pidPost = ($p | ConvertFrom-Json).data.id
Call PATCH "/api/v1/posts/$pidPost" '{"body":"Smoke test edit #nasibWNI"}' | Out-Null
$c = Call POST "/api/v1/posts/$pidPost/comments" '{"body":"Komentar smoke"}' 201
$cid = ($c | ConvertFrom-Json).data.id
Call PATCH "/api/v1/comments/$cid" '{"body":"Komentar edit"}' | Out-Null
Call DELETE "/api/v1/comments/$cid" | Out-Null
Call DELETE "/api/v1/posts/$pidPost" | Out-Null

'== Bank Soal, Generator & Kategori =='
Call GET '/api/v1/categories' | Out-Null
Call POST '/api/v1/admin/questions/generate' '{"count":5,"seed":99}' 201 | Out-Null
Call GET '/api/v1/admin/categories' | Out-Null
Call GET '/api/v1/admin/question-flags' | Out-Null

'== Latihan (sesi practice) =='
$session = Call POST '/api/v1/practice-sessions' '{"mode":"LANGSUNG","count":5}' 201
$sessionId = ($session | ConvertFrom-Json).data.id
Call GET "/api/v1/practice-sessions/$sessionId" | Out-Null
$detail = (Call GET "/api/v1/practice-sessions/$sessionId" | ConvertFrom-Json).data
$firstQ = $detail.answers[0].questionId
Call POST "/api/v1/practice-sessions/$sessionId/answers" ('{"questionId":"' + $firstQ + '","chosenKey":"A"}') | Out-Null
Call POST "/api/v1/practice-sessions/$sessionId/finish" | Out-Null

'== Tryout & Penilaian =='
$tryoutId = (Call GET '/api/v1/tryouts' | ConvertFrom-Json).data[0].id
$start = Call POST '/api/v1/tryout-attempts' ('{"tryoutId":"' + $tryoutId + '"}') 201
$startObj = $start | ConvertFrom-Json
$aid = $startObj.data.id; $qid = $startObj.data.questions[0].id
Call PUT "/api/v1/tryout-attempts/$aid/answers/$qid" '{"chosenKey":"A","isFlagged":true}' | Out-Null
Call POST "/api/v1/tryout-attempts/$aid/submit" | Out-Null
Call GET "/api/v1/tryout-attempts/$aid" | Out-Null

'== Notifikasi, Pengumuman & Admin =='
Call GET '/api/v1/me/notification-prefs' | Out-Null
Call PATCH '/api/v1/me/notification-prefs' '{"prefs":{"POST_LIKE":false}}' | Out-Null
Call PATCH '/api/v1/me/notification-prefs' '{"prefs":{"POST_LIKE":true}}' | Out-Null
Call GET '/api/v1/announcements' | Out-Null
Call GET '/api/v1/dashboard' | Out-Null
Call GET '/api/v1/admin/audit-logs' | Out-Null
Call GET '/api/v1/admin/stats' | Out-Null

"== HASIL: $pass lulus, $fail gagal =="
if ($fail -gt 0) { exit 1 }
