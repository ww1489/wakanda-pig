# Crops a region of a PNG and scales it up, or samples pixel colors.
# Crop:   powershell -File scripts/crop.ps1 -In ref.png -Out crop.png -X 0 -Y 0 -W 300 -H 200 [-Scale 2]
# Sample: powershell -File scripts/crop.ps1 -In ref.png -Sample "10,10;20,30"
param(
    [Parameter(Mandatory)] [string] $In,
    [string] $Out,
    [int] $X = 0, [int] $Y = 0, [int] $W = 0, [int] $H = 0,
    [double] $Scale = 2,
    [string] $Sample
)
$ErrorActionPreference = 'Stop'
if (-not $Sample) {
    if (-not $Out) { throw 'Supply -Out when cropping.' }
    $full = $ExecutionContext.SessionState.Path.GetUnresolvedProviderPathFromPSPath($Out)
}
Add-Type -AssemblyName System.Drawing
$src = [System.Drawing.Bitmap]::FromFile((Resolve-Path -LiteralPath $In).Path)
try {
    if ($Sample) {
        foreach ($pt in $Sample.Split(';')) {
            if ($pt -notmatch '^\s*(\d+)\s*,\s*(\d+)\s*$') { throw "Invalid sample point: $pt" }
            $sx = [int]$Matches[1]; $sy = [int]$Matches[2]
            if ($sx -ge $src.Width -or $sy -ge $src.Height) { throw "Sample outside image: $pt" }
            $c = $src.GetPixel($sx, $sy)
            "{0},{1} #{2:X2}{3:X2}{4:X2}" -f $sx, $sy, $c.R, $c.G, $c.B
        }
        return
    }
    if (-not $PSBoundParameters.ContainsKey('W')) { $W = $src.Width - $X }
    if (-not $PSBoundParameters.ContainsKey('H')) { $H = $src.Height - $Y }
    if ($X -lt 0 -or $Y -lt 0 -or $W -le 0 -or $H -le 0 -or $X + $W -gt $src.Width -or $Y + $H -gt $src.Height) { throw 'Crop rectangle is empty or outside the image.' }
    if ($Scale -le 0) { throw 'Scale must be positive.' }
    $dw = [int]($W * $Scale); $dh = [int]($H * $Scale)
    if ($dw -le 0 -or $dh -le 0) { throw 'Scaled image would be empty.' }
    $dst = New-Object System.Drawing.Bitmap $dw, $dh
    try {
        $g = [System.Drawing.Graphics]::FromImage($dst)
        try {
            $g.InterpolationMode = [System.Drawing.Drawing2D.InterpolationMode]::NearestNeighbor
            $g.PixelOffsetMode = [System.Drawing.Drawing2D.PixelOffsetMode]::Half
            $g.DrawImage($src, (New-Object System.Drawing.Rectangle 0, 0, $dw, $dh), (New-Object System.Drawing.Rectangle $X, $Y, $W, $H), [System.Drawing.GraphicsUnit]::Pixel)
        } finally { $g.Dispose() }
        $dst.Save($full, [System.Drawing.Imaging.ImageFormat]::Png)
    } finally { $dst.Dispose() }
    "cropped ${W}x${H}@${X},${Y} x$Scale -> $Out"
} finally { $src.Dispose() }
