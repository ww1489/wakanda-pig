param(
    [string] $Executable = "$PSScriptRoot\..\build\windows-amd64\Wakanda PiG.exe",
    [string] $IconOutput = "$PSScriptRoot\..\build\exe-icon.png"
)
$ErrorActionPreference = 'Stop'
$exe = [System.IO.Path]::GetFullPath($Executable)
$info = [System.Diagnostics.FileVersionInfo]::GetVersionInfo($exe)
if ($info.ProductName -ne 'Wakanda PiG') { throw "Wrong executable product name: $($info.ProductName)" }
if ([System.IO.Path]::GetFileName($exe) -ne 'Wakanda PiG.exe') { throw 'Wrong executable filename.' }
Add-Type -AssemblyName System.Drawing
$icon = [System.Drawing.Icon]::ExtractAssociatedIcon($exe)
if (-not $icon) { throw 'The executable has no application icon.' }
$bitmap = $icon.ToBitmap()
try {
    $pink = 0
    for ($y = 0; $y -lt $bitmap.Height; $y++) {
        for ($x = 0; $x -lt $bitmap.Width; $x++) {
            $c = $bitmap.GetPixel($x, $y)
            if ($c.A -gt 128 -and $c.R -gt 190 -and $c.G -gt 60 -and $c.G -lt 230 -and $c.B -gt $c.G -and $c.R -gt $c.B) { $pink++ }
        }
    }
    if ($pink -lt $bitmap.Width * $bitmap.Height / 10) { throw 'The embedded executable icon is not the pink PiG artwork.' }
    $bitmap.Save([System.IO.Path]::GetFullPath($IconOutput), [System.Drawing.Imaging.ImageFormat]::Png)
    "PASS: product name '$($info.ProductName)', executable name, and embedded pink PiG icon."
    "Extracted executable icon: $IconOutput"
} finally {
    $bitmap.Dispose()
    $icon.Dispose()
}
