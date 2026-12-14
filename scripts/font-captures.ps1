param(
    [string] $Executable = "$PSScriptRoot\..\build\wakanda-pig-e2e.exe",
    [string] $Output = "$PSScriptRoot\..\build\font-comparison"
)
$ErrorActionPreference = 'Stop'
Import-Module "$PSScriptRoot\Automation.psm1"
$Client = Resolve-MyGoClient
Add-Type -AssemblyName System.Drawing
Add-Type @'
using System;
using System.Runtime.InteropServices;
public static class FontCapture {
    [StructLayout(LayoutKind.Sequential)] public struct RECT { public int Left, Top, Right, Bottom; }
    [DllImport("user32.dll")] public static extern bool SetProcessDPIAware();
    [DllImport("user32.dll")] public static extern bool GetClientRect(IntPtr hwnd, out RECT rect);
    [DllImport("user32.dll")] public static extern bool PrintWindow(IntPtr hwnd, IntPtr dc, uint flags);
}
'@
[void][FontCapture]::SetProcessDPIAware()
$Output = [IO.Path]::GetFullPath($Output)
New-Item -ItemType Directory -Force -Path $Output | Out-Null
$config = Join-Path $Output ('config-' + [Guid]::NewGuid().ToString('N'))
$socket = Join-Path $env:TEMP ('font-' + [Guid]::NewGuid().ToString('N') + '.sock')
$driver = @{ Client = $Client; Session = 'fonts-' + [Guid]::NewGuid().ToString('N') }
$previousSocket, $previousConfig = $env:MYGO_AUTOMATION, $env:WAKANDA_PIG_CONFIG_DIR
$app = $null
$connected = $false
function Press([string] $key) {
    $node = Get-MyGoNode $driver $key
    if (-not $node) { throw "Missing font comparison control: $key" }
    if ($node.actions -contains 'scrollIntoView') {
        Invoke-MyGo @driver -Arguments @('act', "key=$key", 'scrollIntoView', '--settle') | Out-Null
    }
    Invoke-MyGo @driver -Arguments @('press', "key=$key", '--settle') | Out-Null
}
function Choice([string] $key, [string] $label) {
    Press $key
    Invoke-MyGoLabel $driver $label
}
function Capture([string] $name) {
    Invoke-MyGo @driver -Arguments @('wait') | Out-Null
    $app.Refresh()
    $rect = New-Object FontCapture+RECT
    if (-not [FontCapture]::GetClientRect($app.MainWindowHandle, [ref]$rect)) { throw 'Cannot read native client bounds.' }
    $bitmap = [Drawing.Bitmap]::new($rect.Right, $rect.Bottom)
    try {
        $graphics = [Drawing.Graphics]::FromImage($bitmap)
        $dc = $graphics.GetHdc()
        try {
            if (-not [FontCapture]::PrintWindow($app.MainWindowHandle, $dc, 3)) { throw 'Native capture failed.' }
        } finally { $graphics.ReleaseHdc($dc); $graphics.Dispose() }
        $bitmap.Save((Join-Path $Output "$name.png"), [Drawing.Imaging.ImageFormat]::Png)
    } finally { $bitmap.Dispose() }
}
try {
    if (Get-Process -Name ([IO.Path]::GetFileNameWithoutExtension($Executable)) -ErrorAction SilentlyContinue) { throw 'Another automation build is running.' }
    $env:MYGO_AUTOMATION, $env:WAKANDA_PIG_CONFIG_DIR = $socket, $config
    $app = Start-Process -FilePath ([IO.Path]::GetFullPath($Executable)) -PassThru
    $clock = [Diagnostics.Stopwatch]::StartNew()
    do {
        $app.Refresh()
        if ($app.HasExited) { throw 'Font comparison app exited before opening.' }
        if ($clock.ElapsedMilliseconds -gt 10000) { throw 'Font comparison window did not open.' }
        Start-Sleep -Milliseconds 50
    } while ($app.MainWindowHandle -eq 0)
    Invoke-MyGo @driver -Arguments @('open', '--socket', $socket) | Out-Null
    $connected = $true
    Invoke-MyGo @driver -Arguments @('key', 'Ctrl+,', '--settle') | Out-Null
    Press 'theme-mode-light'
    foreach ($case in @(
        @{ Name = 'theme-standard'; Font = '跟随主题'; Size = '标准' },
        @{ Name = 'system-standard'; Font = '系统默认'; Size = '标准' },
        @{ Name = 'theme-large'; Font = '跟随主题'; Size = '大号' }
    )) {
        Choice 'ui-font' $case.Font
        Choice 'ui-size' $case.Size
        Capture ($case.Name + '-settings')
        Press 'ui-font'
        Capture ($case.Name + '-font-menu')
        Invoke-MyGo @driver -Arguments @('key', 'Escape', '--settle') | Out-Null
        Press 'settings-back'
        Capture ($case.Name + '-home')
        Invoke-MyGo @driver -Arguments @('key', 'Ctrl+,', '--settle') | Out-Null
    }
    Write-Output "Captured native font comparisons without resampling: $Output"
} finally {
    try {
        if ($connected) { Invoke-MyGo @driver -Arguments @('close') | Out-Null }
    } finally {
        try {
            if ($app -and -not $app.HasExited) { $app.Kill(); $app.WaitForExit() }
        } finally {
            $env:MYGO_AUTOMATION, $env:WAKANDA_PIG_CONFIG_DIR = $previousSocket, $previousConfig
            if (Test-Path $config) { Remove-Item -Recurse -Force $config }
        }
    }
}
