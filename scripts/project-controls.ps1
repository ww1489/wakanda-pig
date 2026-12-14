#requires -Version 7.3
param(
    [string] $Socket = "$env:TEMP\wakanda-pig.sock",
    [string] $Client,
    [string] $Folder = "$PSScriptRoot\..\resources",
    [string] $Output = "$PSScriptRoot\..\build",
    [int] $ProcessId
)
$ErrorActionPreference = 'Stop'
$session = 'wakanda-project-controls'
Add-Type -AssemblyName System.Drawing
Import-Module "$PSScriptRoot\Automation.psm1"
$driver = @{Client = Resolve-MyGoClient $Client; Session = $session}
Initialize-MyGoPicker
function Node([string] $Key) { Get-MyGoNode $driver $Key }
function Capture([string] $Name) { Save-MyGoScreenshot $driver (Join-Path $Output $Name) | Out-Null }
Invoke-MyGo @driver -Arguments @('open', '--socket', $Socket) | Out-Null
try {
    $window = (Invoke-MyGo @driver -Arguments @('windows','--json') | ConvertFrom-Json).windows[0]
    $app = Get-MyGoProcess $window.title $ProcessId $Socket
    $footer = Node 'project-toolbar'
    $chip = Node 'project-chip'
    $composer = @((Get-MyGoTree $driver).nodes | Where-Object { $_.label -eq '任务编辑框' })[0]
    if ($footer.bounds.height -ne 38 -or $chip.bounds.height -ne 32 -or $footer.bounds.width -ne $composer.bounds.width) { throw 'Footer or project chip dimensions are incorrect.' }
    Invoke-MyGo @driver -Arguments @('fill', 'key=draft', '保留目录选择测试草稿', '--settle') | Out-Null
    Invoke-MyGo @driver -Arguments @('pointer', 'move', 'key=project-chip', '--settle') | Out-Null
    Capture 'project-chip-hover.png'
    Invoke-MyGo @driver -Arguments @('click', 'key=clear-project', '--settle') | Out-Null
    if (-not (Node 'choose-folder') -or (Node 'draft').value -ne '保留目录选择测试草稿') { throw 'Clearing the project removed the draft or omitted the folder picker.' }
    Capture 'project-empty.png'
    Invoke-MyGo @driver -Arguments @('press', 'key=choose-folder') | Out-Null
    $dialog = [MyGoPicker]::Dialog($app.Id, '选择文件夹')
    $path = [System.IO.Path]::GetFullPath($Folder)
    [MyGoPicker]::Choose($dialog, 1152, $path)
    Invoke-MyGo @driver -Arguments @('wait', 'key=project-chip', '--timeout', '5s') | Out-Null
    if ((Node 'project-list').description -ne $path) { throw 'The native picker did not return the selected directory path.' }
    Capture 'project-native-selected.png'
    Invoke-MyGo @driver -Arguments @('press', 'key=clear-project', '--settle') | Out-Null
    Invoke-MyGo @driver -Arguments @('press', 'key=choose-folder') | Out-Null
    $dialog = [MyGoPicker]::Dialog($app.Id, '选择文件夹')
    [MyGoPicker]::Click($dialog, 2)
    $clock = [System.Diagnostics.Stopwatch]::StartNew()
    do {
        $picker = Node 'choose-folder'
        if ($picker -and $picker.states -notcontains 'disabled') { break }
        Start-Sleep -Milliseconds 50
    } while ($clock.ElapsedMilliseconds -lt 5000)
    if (-not $picker -or $picker.states -contains 'disabled' -or (Node 'project-chip')) { throw 'Canceling the directory picker did not restore the empty selection.' }
    Invoke-MyGo @driver -Arguments @('press', 'key=project-test2', '--settle') | Out-Null
    if (-not (Node 'task-minimax')) { Invoke-MyGo @driver -Arguments @('press', 'key=project-test2', '--settle') | Out-Null }
    Invoke-MyGo @driver -Arguments @('pointer', 'move', 'key=task-minimax', '--settle') | Out-Null
    $row = (Node 'conversation-row-minimax').bounds
    $probeX = [int][math]::Round($row.x + $row.width + 6)
    $probeY = [int][math]::Round($row.y + 24)
    $clock.Restart()
    do {
        Capture 'conversation-hover.png'
        $image = [System.Drawing.Bitmap]::FromFile((Join-Path $Output 'conversation-hover.png'))
        try { $pixel = $image.GetPixel($probeX, $probeY) } finally { $image.Dispose() }
        $previewVisible = $pixel.R -lt 245 -and $pixel.G -lt 245 -and $pixel.B -lt 245
    } while (-not $previewVisible -and $clock.ElapsedMilliseconds -lt 5000)
    if (-not $previewVisible) { throw 'The preview card border did not appear beside the hovered conversation.' }
    Invoke-MyGo @driver -Arguments @('pointer', 'move', 'key=task-enigma', '--settle') | Out-Null
    Invoke-MyGo @driver -Arguments @('click', 'key=pin-enigma', '--settle') | Out-Null
    if ((Node 'pin-enigma').states -notcontains 'checked' -or (Node 'task-enigma').bounds.y -ge (Node 'task-minimax').bounds.y) { throw 'Pinning did not move the conversation to the top.' }
    Invoke-MyGo @driver -Arguments @('pointer', 'move', 'key=task-enigma', '--settle') | Out-Null
    Invoke-MyGo @driver -Arguments @('click', 'key=pin-enigma', '--settle') | Out-Null
    if ((Node 'task-enigma').bounds.y -le (Node 'task-minimax').bounds.y) { throw 'Unpinning did not restore conversation order.' }
    Invoke-MyGo @driver -Arguments @('pointer', 'move', 'key=task-turing', '--settle') | Out-Null
    Invoke-MyGo @driver -Arguments @('click', 'key=delete-turing', '--settle') | Out-Null
    Invoke-MyGoLabel $driver '取消'
    if (-not (Node 'task-turing')) { throw 'Canceling deletion removed a conversation.' }
    Invoke-MyGo @driver -Arguments @('pointer', 'move', 'key=task-turing', '--settle') | Out-Null
    Invoke-MyGo @driver -Arguments @('click', 'key=delete-turing', '--settle') | Out-Null
    Invoke-MyGoLabel $driver '删除'
    if ((Node 'task-turing') -or -not (Node 'task-minimax')) { throw 'Deletion did not remove only the chosen conversation.' }
    Invoke-MyGo @driver -Arguments @('fill', 'key=draft', '', '--settle') | Out-Null
    'PASS: footer dimensions, clear project, native directory selection and cancellation, preview card, pinning, unpinning, and confirmed deletion.'
} finally {
    Invoke-MyGo @driver -Arguments @('close') | Out-Null
}
