param(
    [string]$Executable = "$PSScriptRoot\..\build\models-e2e.exe",
    [string]$Client,
    [string]$Output = "$PSScriptRoot\..\build\models-smoke"
)
$ErrorActionPreference = 'Stop'
Import-Module "$PSScriptRoot\Automation.psm1"
$run = [guid]::NewGuid().ToString('N')
$driver = @{ Client=(Resolve-MyGoClient $Client); Session="models-$run" }
$Output = [IO.Path]::GetFullPath($Output)
$config = Join-Path $Output "config-$run"
$previousSocket = $env:MYGO_AUTOMATION
$previousConfig = $env:WAKANDA_PIG_CONFIG_DIR
function Press($key) { Invoke-MyGo @driver -Arguments @('press',"key=$key",'--settle') | Out-Null }
function Fill($key,$value) { Invoke-MyGo @driver -Arguments @('fill',"key=$key",$value,'--settle') | Out-Null }
function Shot($name) { Save-MyGoScreenshot $driver (Join-Path $Output "$name.png") -Wait | Out-Null }
function Await-Node($key) {
    $timer = [Diagnostics.Stopwatch]::StartNew()
    do {
        $n = Get-MyGoNode $driver $key
        if ($n) { return $n }
    } while ($timer.ElapsedMilliseconds -lt 5000)
    Shot 'failure'
    throw "Missing control: $key"
}
function Open-App {
    $env:MYGO_AUTOMATION = Join-Path $env:TEMP "wp-$([guid]::NewGuid().ToString('N')).sock"
    $script:app = Start-Process -FilePath $Executable -NoNewWindow -PassThru
    $null = $app.Handle
    $timer = [Diagnostics.Stopwatch]::StartNew()
    do {
        $app.Refresh()
        if ($app.HasExited) { throw 'Isolated MyGo app exited early. Check for another running instance.' }
        if ($app.MainWindowHandle -eq [IntPtr]::Zero) { $null = $app.WaitForExit(50) }
    } while ($app.MainWindowHandle -eq [IntPtr]::Zero -and $timer.ElapsedMilliseconds -lt 10000)
    if ($app.MainWindowHandle -eq [IntPtr]::Zero) {throw 'Missing native window.'}
    Invoke-MyGo @driver -Arguments @('open','--socket',$env:MYGO_AUTOMATION) | Out-Null
    $script:opened = $true
    Invoke-MyGo @driver -Arguments @('wait') | Out-Null
    Invoke-MyGo @driver -Arguments @('key','Ctrl+,','--settle') | Out-Null
    Press 'theme-mode-dark'
    Press 'settings-models'
    $null = Await-Node 'provider-add'
}
function Close-App {
    Invoke-MyGo @driver -Arguments @('press','key=window-close') | Out-Null
    if (!$app.WaitForExit(5000) -or $app.ExitCode -ne 0) { throw 'MyGo did not close normally.' }
    Invoke-MyGo @driver -Arguments @('close') | Out-Null
    $script:opened = $false
    $app.Dispose()
    $script:app = $null
}
try {
    $env:WAKANDA_PIG_CONFIG_DIR = $config
    $null = New-Item -ItemType Directory -Path $config
    Open-App
    Shot 'empty'
    foreach ($service in @('Atlas','Orion','Gemini')) {
        Press 'provider-add'
        if ($service -eq 'Atlas') { Shot 'chooser' }
        Press 'provider-custom'
        Fill 'provider-name' $service
        Fill 'provider-url' 'https://example.invalid/v1'
        Press 'model-manual'
        Fill 'model-id' "$service-chat"
        Press 'model-apply'
        if ($service -eq 'Atlas') { Shot 'editor' }
        Press 'provider-save'
        $timer = [Diagnostics.Stopwatch]::StartNew()
        do { $row = (Get-MyGoTree $driver).nodes | Where-Object { $_.key -like 'provider-edit-*' -and $_.label -like "*$service" } | Select-Object -First 1 } while (!$row -and $timer.ElapsedMilliseconds -lt 5000)
        if (!$row) { Shot 'failure'; throw "Provider missing after save: $service" }
    }
    $id = $row.key.Substring('provider-edit-'.Length)
    Shot 'services'
    Press "provider-toggle-$id"
    Press 'settings-back'
    Press 'model'
    Press 'model-list'
    $labels = (Get-MyGoTree $driver).nodes.label
    if ($labels -notcontains 'Atlas-chat' -or $labels -contains 'Gemini-chat') {throw 'Wrong enabled services in composer'}
    Invoke-MyGo @driver -Arguments @('key','Escape','--settle') | Out-Null
    Close-App
    Open-App
    $null = Await-Node "provider-edit-$id"
    Press 'settings-back'
    Press 'model'
    Press 'model-list'
    $labels = (Get-MyGoTree $driver).nodes.label
    if ($labels -notcontains 'Atlas-chat' -or $labels -contains 'Gemini-chat') {throw 'Disabled provider was restored on restart'}
    Invoke-MyGo @driver -Arguments @('key','Escape','--settle') | Out-Null
    Invoke-MyGo @driver -Arguments @('key','Ctrl+,','--settle') | Out-Null
    Shot 'reopened'
    Close-App
    Write-Output 'PASS: native settings, three saved providers, toggle, composer and restart.'
} finally {
    if ($opened) {
        try {Invoke-MyGo @driver -Arguments @('close') | Out-Null} catch {Write-Warning $_}
    }
    if ($app -and !$app.HasExited) { $null = $app.CloseMainWindow() }
    $env:MYGO_AUTOMATION = $previousSocket
    $env:WAKANDA_PIG_CONFIG_DIR = $previousConfig
}
