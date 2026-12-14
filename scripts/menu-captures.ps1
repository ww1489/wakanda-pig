param(
    [string] $Socket = "$env:TEMP\wakanda-pig.sock",
    [string] $Client,
    [string] $Output = "$PSScriptRoot\..\build"
)
$ErrorActionPreference = 'Stop'
$session = 'wakanda-pig-menu-captures'
Import-Module "$PSScriptRoot\Automation.psm1"
$driver = @{Client = Resolve-MyGoClient $Client; Session = $session}
function Capture([string] $Name) { Save-MyGoScreenshot $driver (Join-Path $Output $Name) -Wait }
Invoke-MyGo @driver -Arguments @('open', '--socket', $Socket) | Out-Null
try {
    Invoke-MyGo @driver -Arguments @('press', 'key=add-content', '--settle') | Out-Null
    Capture 'updated-add-menu.png'
    Invoke-MyGo @driver -Arguments @('key', 'Escape') | Out-Null
    Invoke-MyGo @driver -Arguments @('press', 'key=permission', '--settle') | Out-Null
    Capture 'updated-permission-menu.png'
    Invoke-MyGo @driver -Arguments @('key', 'Escape') | Out-Null
    Invoke-MyGo @driver -Arguments @('press', 'key=model', '--settle') | Out-Null
    Capture 'updated-model-root.png'
    Invoke-MyGo @driver -Arguments @('press', 'key=model-list', '--settle') | Out-Null
    Capture 'updated-model-list.png'
    Invoke-MyGo @driver -Arguments @('fill', 'key=model-search', 'opus', '--settle') | Out-Null
    $tree = Get-MyGoTree $driver
    if (@($tree.nodes | Where-Object { $_.label -eq 'claude-opus-5-5' }).Count -ne 1) { throw 'Search omitted the matching model.' }
    if (@($tree.nodes | Where-Object { $_.label -eq 'gpt-6-astra' }).Count -ne 0) { throw 'Search retained an unrelated model.' }
    Capture 'updated-model-search.png'
    Invoke-MyGo @driver -Arguments @('key', 'Escape') | Out-Null
    Invoke-MyGo @driver -Arguments @('press', 'key=model', '--settle') | Out-Null
    Invoke-MyGo @driver -Arguments @('press', 'key=advisor-list', '--settle') | Out-Null
    Capture 'updated-advisor-menu.png'
    Invoke-MyGo @driver -Arguments @('key', 'Escape') | Out-Null
    Invoke-MyGo @driver -Arguments @('click', 'key=panel-toggle', '--settle') | Out-Null
    Capture 'updated-workspace.png'
    Invoke-MyGo @driver -Arguments @('click', 'key=panel-toggle', '--settle') | Out-Null
    $tree = Get-MyGoTree $driver
    if (@($tree.nodes | Where-Object { $_.label -eq '从这里开始' }).Count -ne 0) { throw 'Workspace close control was covered.' }
    'PASS: menu screenshots, model filtering, and pointer-operated workspace toggle.'
} finally {
    Invoke-MyGo @driver -Arguments @('close') | Out-Null
}
