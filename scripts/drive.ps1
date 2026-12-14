# Drives a window with the real pointer, then captures it, so a state that
# only exists while hovered or open (menus, hover fills) lands in a PNG.
# Steps are "move:x,y", "click:x,y", "wait:ms" or "type:text", in window coordinates.
#   powershell -File scripts/drive.ps1 -Process "MiniMax Code" -Steps "click:1030,445;wait:400;move:1000,488" -Out ref/x.png
param(
    [Parameter(Mandatory)] [string] $Process,
    [Parameter(Mandatory)] [string] $Steps,
    [string] $Out,
    [long] $WindowHandle = 0,
    [int] $ProcessId
)

$ErrorActionPreference = 'Stop'
Add-Type -AssemblyName System.Drawing
Add-Type -AssemblyName System.Windows.Forms
Add-Type @"
using System;
using System.Runtime.InteropServices;
public static class Drv {
    [StructLayout(LayoutKind.Sequential)] public struct RECT { public int L, T, R, B; }
    [DllImport("user32.dll")] public static extern bool SetProcessDPIAware();
    [DllImport("user32.dll")] public static extern bool SetForegroundWindow(IntPtr h);
    [DllImport("user32.dll")] public static extern IntPtr GetForegroundWindow();
    [DllImport("user32.dll")] public static extern uint GetWindowThreadProcessId(IntPtr h, out uint pid);
    public static uint Owner(IntPtr h) { uint pid; GetWindowThreadProcessId(h, out pid); return pid; }
    [StructLayout(LayoutKind.Sequential)] public struct Point { public int X, Y; }
    [DllImport("user32.dll")] public static extern IntPtr WindowFromPoint(Point point);
    [DllImport("user32.dll")] public static extern bool GetCursorPos(out Point point);
    public static uint PointerOwner() { Point p; return GetCursorPos(out p) ? Owner(WindowFromPoint(p)) : 0; }
    [DllImport("user32.dll")] public static extern bool SetCursorPos(int x, int y);
    [DllImport("user32.dll")] public static extern void mouse_event(int f, int x, int y, int d, IntPtr e);
    [DllImport("dwmapi.dll")] public static extern int DwmGetWindowAttribute(IntPtr h, int attr, out RECT r, int size);
}
"@
[void][Drv]::SetProcessDPIAware()

$windows = @(Get-Process -Name $Process | Where-Object { $_.MainWindowHandle -ne 0 -and (-not $ProcessId -or $_.Id -eq $ProcessId) })
if ($windows.Count -ne 1) { throw "Expected one $Process window; found $($windows.Count). Supply -ProcessId." }
$p = $windows[0]
$h = if ($WindowHandle) { [IntPtr]$WindowHandle } else { $p.MainWindowHandle }
if ([Drv]::Owner($h) -ne $p.Id) { throw 'WindowHandle is not owned by the selected process.' }
function Assert-Foreground {
    if ([Drv]::Owner([Drv]::GetForegroundWindow()) -ne $p.Id) { throw 'Target process does not own the foreground window. Stopping input.' }
}
if (-not [Drv]::SetForegroundWindow($h)) { throw 'Windows refused to activate the target window.' }
Start-Sleep -Milliseconds 400
$r = New-Object Drv+RECT
$result = [Drv]::DwmGetWindowAttribute($h, 9, [ref]$r, 16)
if ($result -ne 0 -or $r.R -le $r.L -or $r.B -le $r.T) { throw "Cannot locate visible bounds of window $h. No input was sent." }

function Move-Pointer([string] $Coordinates) {
    if ($Coordinates -notmatch '^(-?\d+),(-?\d+)$') { throw "Invalid pointer coordinates: $Coordinates" }
    $point = New-Object Drv+Point
    $point.X = $r.L + [int]$Matches[1]; $point.Y = $r.T + [int]$Matches[2]
    if ([Drv]::Owner([Drv]::WindowFromPoint($point)) -ne $p.Id -or -not [Drv]::SetCursorPos($point.X, $point.Y)) { throw 'Cannot position pointer over the target process.' }
}
function Assert-PointerTarget {
    Assert-Foreground
    if ([Drv]::PointerOwner() -ne $p.Id) { throw 'Pointer is no longer over the target process.' }
}
foreach ($step in $Steps.Split(';')) {
    $kind, $arg = $step.Split(':', 2)
    Assert-Foreground
    switch ($kind) {
        'move'  { Move-Pointer $arg; Start-Sleep -Milliseconds 150 }
        'click' { Move-Pointer $arg; Start-Sleep -Milliseconds 80
                  Assert-PointerTarget
                  [Drv]::mouse_event(0x2, 0, 0, 0, [IntPtr]::Zero); Start-Sleep -Milliseconds 40; [Drv]::mouse_event(0x4, 0, 0, 0, [IntPtr]::Zero); Start-Sleep -Milliseconds 150 }
        'wait'  { Start-Sleep -Milliseconds ([int]$arg) }
        'wheel' { Assert-PointerTarget; [Drv]::mouse_event(0x800, 0, 0, [int]$arg, [IntPtr]::Zero); Start-Sleep -Milliseconds 300 }
        'type'  { [System.Windows.Forms.SendKeys]::SendWait($arg); Start-Sleep -Milliseconds 150 }
        'key'   { [System.Windows.Forms.SendKeys]::SendWait($arg); Start-Sleep -Milliseconds 150 }
        default { throw "unknown step $step" }
    }
}

if ($Out) {
    $w = $r.R - $r.L; $hh = $r.B - $r.T
    $bmp = New-Object System.Drawing.Bitmap $w, $hh
    $g = [System.Drawing.Graphics]::FromImage($bmp)
    $g.CopyFromScreen($r.L, $r.T, 0, 0, $bmp.Size)
    $g.Dispose()
    $bmp.Save([System.IO.Path]::GetFullPath((Join-Path (Get-Location) $Out)), [System.Drawing.Imaging.ImageFormat]::Png)
    $bmp.Dispose()
    "captured ${w}x${hh} at screen $($r.L),$($r.T) -> $Out"
}
