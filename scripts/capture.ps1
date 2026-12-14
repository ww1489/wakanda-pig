# Captures the main window of a running process to a PNG at physical pixels.
# Usage: powershell -File scripts/capture.ps1 -Process "MiniMax Code" -Out ref.png [-Width 1280 -Height 800]
param(
    [Parameter(Mandatory)] [string] $Process,
    [Parameter(Mandatory)] [string] $Out,
    [int] $Width = 0,
    [int] $Height = 0,
    [int] $X = 40,
    [int] $Y = 20,
    [string] $Rect
)

$ErrorActionPreference = 'Stop'
$full = $ExecutionContext.SessionState.Path.GetUnresolvedProviderPathFromPSPath($Out)
Add-Type -AssemblyName System.Drawing
Add-Type @"
using System;
using System.Runtime.InteropServices;
public static class Win {
    [StructLayout(LayoutKind.Sequential)] public struct RECT { public int L, T, R, B; }
    [DllImport("user32.dll")] public static extern bool SetProcessDPIAware();
    [DllImport("user32.dll")] public static extern bool SetForegroundWindow(IntPtr h);
    [DllImport("user32.dll")] public static extern bool ShowWindow(IntPtr h, int cmd);
    [DllImport("user32.dll")] public static extern bool IsIconic(IntPtr h);
    [DllImport("user32.dll")] public static extern bool MoveWindow(IntPtr h, int x, int y, int w, int hh, bool repaint);
    [DllImport("dwmapi.dll")] public static extern int DwmGetWindowAttribute(IntPtr h, int attr, out RECT r, int size);
}
"@
[void][Win]::SetProcessDPIAware()

$p = Get-Process -Name $Process -ErrorAction Stop | Where-Object { $_.MainWindowHandle -ne 0 } | Select-Object -First 1
if (-not $p) { throw "no window for process $Process" }
$h = $p.MainWindowHandle
$r = New-Object Win+RECT
if ($Rect) {
    # An explicit screen rectangle, for popups the app draws in windows of their own.
    $v = $Rect.Split(',') | ForEach-Object { [int]$_ }
    if ($v.Count -ne 4) { throw '-Rect must be x,y,width,height.' }
    $r.L = $v[0]; $r.T = $v[1]; $r.R = $v[0] + $v[2]; $r.B = $v[1] + $v[3]
} else {
    if ([Win]::IsIconic($h)) { [void][Win]::ShowWindow($h, 9) }
    if (($Width -ne 0 -or $Height -ne 0) -and ($Width -le 0 -or $Height -le 0)) { throw 'Supply both positive width and height when resizing.' }
    if ($Width -gt 0 -and -not [Win]::MoveWindow($h, $X, $Y, $Width, $Height, $true)) { throw 'Could not resize window.' }
    [void][Win]::SetForegroundWindow($h)
    Start-Sleep -Milliseconds 700
    # DWMWA_EXTENDED_FRAME_BOUNDS = 9: the visible frame, without the invisible resize borders.
    if ([Win]::DwmGetWindowAttribute($h, 9, [ref]$r, 16) -ne 0) { throw 'Cannot read visible window bounds.' }
}
$w = $r.R - $r.L; $hh = $r.B - $r.T
if ($w -le 0 -or $hh -le 0) { throw 'Capture rectangle must have positive dimensions.' }
$bmp = New-Object System.Drawing.Bitmap $w, $hh
try {
    $g = [System.Drawing.Graphics]::FromImage($bmp)
    try { $g.CopyFromScreen($r.L, $r.T, 0, 0, $bmp.Size) } finally { $g.Dispose() }
    $bmp.Save($full, [System.Drawing.Imaging.ImageFormat]::Png)
} finally { $bmp.Dispose() }
"captured ${w}x${hh} at screen $($r.L),$($r.T) -> $Out"
