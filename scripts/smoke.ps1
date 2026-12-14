#requires -Version 7.3
param(
    [string] $Socket = "$env:TEMP\wakanda-pig.sock",
    [string] $Client,
    [string] $Session = 'wakanda-pig-smoke',
    [string] $Output = "$PSScriptRoot\..\build\home.png"
)
$ErrorActionPreference = 'Stop'

Import-Module "$PSScriptRoot\Automation.psm1"
$driver = @{Client = Resolve-MyGoClient $Client; Session = $Session}

function Assert-True {
    param([bool] $Condition, [string] $Message)
    if (-not $Condition) { throw $Message }
}

function Assert-MenuChoice {
    param([string] $Key, [string] $Choice, [string] $Original, [string] $PageKey = '')
    Invoke-MyGo @driver -Arguments @('press', "key=$Key", '--settle') | Out-Null
    if ($PageKey) { Invoke-MyGo @driver -Arguments @('press', "key=$PageKey", '--settle') | Out-Null }
    Invoke-MyGoLabel $driver $Choice
    Invoke-MyGo @driver -Arguments @('press', "key=$Key", '--settle') | Out-Null
    if ($PageKey) { Invoke-MyGo @driver -Arguments @('press', "key=$PageKey", '--settle') | Out-Null }
    $chosen = @((Get-MyGoTree $driver).nodes | Where-Object { $_.label -eq $Choice -and $_.states -contains 'checked' })
    Assert-True ($chosen.Count -eq 1) "Selection was not retained: $Choice"
    Invoke-MyGoLabel $driver $Original
}

Invoke-MyGo @driver -Arguments @('open', '--socket', $Socket) | Out-Null
try {
    Invoke-MyGo @driver -Arguments @('wait') | Out-Null
    $windows = Invoke-MyGo @driver -Arguments @('windows', '--json') | ConvertFrom-Json
    Assert-True ($windows.windows.Count -eq 1) 'Expected one app window.'
    Assert-True ($windows.windows[0].kind -eq 'content') 'The app must use MyGo native content.'
    Assert-True ($windows.windows[0].title -eq 'Wakanda PiG') 'The window title must be Wakanda PiG.'

    $tree = Get-MyGoTree $driver
    Assert-True (@($tree.nodes | Where-Object { $_.webView }).Count -eq 0) 'The view contains a webview.'
    foreach ($label in @('新建任务', '轻应用', '插件', '定时', '资料空间', '网站', '远程', 'goking', '卡住的代码')) {
        Assert-True (@($tree.nodes | Where-Object { $_.label -like "*$label*" }).Count -gt 0) "Missing home element: $label"
    }
    foreach ($label in @('3D 网页', '视频生成', 'Hello!', 'Your name')) {
        Assert-True (@($tree.nodes | Where-Object { $_.label -eq $label }).Count -eq 0) "Unexpected element: $label"
    }
    Save-MyGoScreenshot $driver $Output | Out-Null
    $draft = @($tree.nodes | Where-Object { $_.role -eq 'textField' -and $_.states -contains 'multiline' })
    Assert-True ($draft.Count -eq 1) 'Expected one native multiline composer.'
    $selector = 'id=' + $draft[0].id
    Invoke-MyGo @driver -Arguments @('fill', $selector, '原生组件输入测试 Native UI', '--settle') | Out-Null
    $tree = Get-MyGoTree $driver
    $edited = @($tree.nodes | Where-Object { $_.id -eq $draft[0].id })
    Assert-True ($edited[0].value -eq '原生组件输入测试 Native UI') 'Chinese and English text did not reach the composer.'
    Invoke-MyGo @driver -Arguments @('fill', $selector, '', '--settle') | Out-Null
    $tree = Get-MyGoTree $driver
    $cleared = @($tree.nodes | Where-Object { $_.id -eq $draft[0].id })
    Assert-True ($cleared[0].value -eq '' -or $null -eq $cleared[0].value) 'Clearing the composer failed.'
    Assert-MenuChoice 'model' 'gpt-6-astra' 'claude-fable-5-2' 'model-list'
    Assert-MenuChoice 'model' 'M3' '无' 'advisor-list'
    Assert-MenuChoice 'permission' '主动询问' '始终授权'
    Invoke-MyGo @driver -Arguments @('press', 'key=sidebar-close', '--settle') | Out-Null
    Assert-True (@((Get-MyGoTree $driver).nodes | Where-Object { $_.label -eq '最近任务' }).Count -eq 0) 'Sidebar did not collapse.'
    Invoke-MyGo @driver -Arguments @('press', 'key=sidebar-open', '--settle') | Out-Null
    Assert-True (@((Get-MyGoTree $driver).nodes | Where-Object { $_.label -eq '最近任务' }).Count -eq 1) 'Sidebar did not reopen.'
    Invoke-MyGo @driver -Arguments @('press', 'key=panel-toggle', '--settle') | Out-Null
    Assert-True (@((Get-MyGoTree $driver).nodes | Where-Object { $_.label -eq '从这里开始' }).Count -eq 1) 'Workspace panel did not open.'
    Invoke-MyGo @driver -Arguments @('press', 'key=panel-toggle', '--settle') | Out-Null
    Invoke-MyGo @driver -Arguments @('fill', 'key=draft', '演示发送', '--settle') | Out-Null
    Invoke-MyGo @driver -Arguments @('press', 'key=send', '--settle') | Out-Null
    Assert-True (@((Get-MyGoTree $driver).nodes | Where-Object { $_.label -like '*尚未连接模型或任务服务*' }).Count -gt 0) 'Send must disclose demo-only behavior.'
    Invoke-MyGo @driver -Arguments @('press', 'key=dismiss-notice', '--settle') | Out-Null
    Invoke-MyGo @driver -Arguments @('fill', 'key=draft', '', '--settle') | Out-Null
    'PASS: native window, homepage, text input, model and advisor selection, permission selection, sidebar, workspace panel, and demo send.'
} finally {
    Invoke-MyGo @driver -Arguments @('close') | Out-Null
}
