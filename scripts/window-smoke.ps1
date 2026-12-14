param(
    [string] $Socket = "$env:TEMP\wakanda-pig.sock",
    [string] $Client,
    [int] $ProcessId
)
$ErrorActionPreference = 'Stop'
$session = 'wakanda-pig-window-check'
Import-Module "$PSScriptRoot\Automation.psm1"
$driver = @{Client = Resolve-MyGoClient $Client; Session = $session}
Add-Type @'
using System;
using System.Runtime.InteropServices;
public static class WindowCheck {
    [DllImport("user32.dll")] public static extern bool IsIconic(IntPtr window);
    [DllImport("user32.dll")] public static extern bool ShowWindow(IntPtr window, int command);
}
'@
Invoke-MyGo @driver -Arguments @('open', '--socket', $Socket) | Out-Host
try {
    $before = (Invoke-MyGo @driver -Arguments @('windows', '--json') | ConvertFrom-Json).windows[0]
    $process = Get-MyGoProcess $before.title $ProcessId $Socket
    $handle = $process.MainWindowHandle
    Invoke-MyGo @driver -Arguments @('press', 'key=window-maximize', '--settle') | Out-Host
    $maximized = (Invoke-MyGo @driver -Arguments @('windows', '--json') | ConvertFrom-Json).windows[0]
    if ($maximized.bounds.width -le $before.bounds.width) { throw 'Maximize did not enlarge the window.' }
    Invoke-MyGo @driver -Arguments @('press', 'key=window-maximize', '--settle') | Out-Host
    $restored = (Invoke-MyGo @driver -Arguments @('windows', '--json') | ConvertFrom-Json).windows[0]
    if ($restored.bounds.width -ne $before.bounds.width -or $restored.bounds.height -ne $before.bounds.height) { throw 'Restore did not recover the original dimensions.' }
    Invoke-MyGo @driver -Arguments @('press', 'key=window-minimize', '--settle') | Out-Host
    if (-not [WindowCheck]::IsIconic($handle)) { throw 'Minimize did not minimize the native window.' }
    [void][WindowCheck]::ShowWindow($handle, 9)
    Invoke-MyGo @driver -Arguments @('wait') | Out-Host
    if ([WindowCheck]::IsIconic($handle)) { throw 'Window remained minimized after restore.' }
    'PASS: maximize, restore, minimize, and native restore.'
} finally {
    Invoke-MyGo @driver -Arguments @('close') | Out-Host
}
