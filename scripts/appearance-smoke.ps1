param(
    [string] $Executable = "$PSScriptRoot\..\build\wakanda-pig-e2e.exe",
    [string] $Client,
    [string] $Output = "$PSScriptRoot\..\build\appearance-smoke",
    [switch] $SkipSystemTheme
)
$ErrorActionPreference = 'Stop'
Import-Module "$PSScriptRoot\Automation.psm1"
$Client = Resolve-MyGoClient $Client
Initialize-MyGoPicker
Add-Type -AssemblyName System.Drawing
Add-Type -AssemblyName System.Windows.Forms
Add-Type @'
using System;
using System.Diagnostics;
using System.Runtime.InteropServices;
using System.Text;
public static class AppearanceWindow {
    public delegate bool Callback(IntPtr h, IntPtr p);
    [DllImport("user32.dll")] static extern bool EnumWindows(Callback callback, IntPtr p);
    [DllImport("user32.dll")] static extern uint GetWindowThreadProcessId(IntPtr h, out uint pid);
    [DllImport("user32.dll", CharSet=CharSet.Unicode)] static extern int GetClassName(IntPtr h, StringBuilder text, int n);
    [DllImport("user32.dll")] public static extern bool SetWindowPos(IntPtr h, IntPtr after, int x, int y, int width, int height, uint flags);
    [DllImport("user32.dll", CharSet=CharSet.Unicode)] static extern IntPtr SendMessageTimeout(IntPtr h, uint message, IntPtr w, string text, uint flags, uint timeout, out IntPtr result);
    // MyGo receives system theme changes on its hidden MyGoApp window. The
    // notification goes to the test process alone, so other apps never see it.
    public static void ThemeChanged(uint process) {
        IntPtr window = IntPtr.Zero;
        EnumWindows(delegate(IntPtr h, IntPtr p) {
            uint pid; GetWindowThreadProcessId(h, out pid);
            var cls = new StringBuilder(64); GetClassName(h, cls, 64);
            if (pid == process && cls.ToString() == "MyGoApp") { window = h; return false; }
            return true;
        }, IntPtr.Zero);
        if (window == IntPtr.Zero) throw new Exception("MyGo system-event window is missing.");
        IntPtr result;
        if (SendMessageTimeout(window, 0x1A, IntPtr.Zero, "ImmersiveColorSet", 2, 2000, out result) == IntPtr.Zero)
            throw new Exception("App did not accept Windows theme notification.");
    }
}
'@
$run = [Guid]::NewGuid().ToString('N')
$Output = [IO.Path]::GetFullPath($Output)
$Executable = [IO.Path]::GetFullPath($Executable)
$configDir = Join-Path $Output "config-$run"
$configFile = Join-Path $configDir 'appearance.json'
$session = "appearance-$run"
$driver = @{Client = $Client; Session = $session}
$sessionOpen = $false
$socket = Join-Path $env:TEMP "wakanda-$run.sock"
$previousSocket = $env:MYGO_AUTOMATION
$previousConfig = $env:WAKANDA_PIG_CONFIG_DIR
$registry = $null
$themeTouched = $false
$app = $null
$clipboardTouched = $false
$clipboardSafe = $false
function Backup-Clipboard {
    # Clone only formats we can materialize without borrowing the source owner's handles.
    if ([Threading.Thread]::CurrentThread.GetApartmentState() -ne 'STA') { return $false }
    $source = [Windows.Forms.Clipboard]::GetDataObject()
    $script:backup = New-Object Windows.Forms.DataObject
    if ($source) {
        foreach ($format in $source.GetFormats($false)) {
            if ($format -notin 'UnicodeText','Text','OEMText','Locale') { return $false }
            $value = $source.GetData($format, $false)
            if ($value -is [IO.MemoryStream]) { $value = [IO.MemoryStream]::new($value.ToArray()) }
            elseif ($value -isnot [string]) { return $false }
            $backup.SetData($format, $false, $value)
        }
    }
    return $true
}
function Node([string] $Key) { Get-MyGoNode $driver $Key }
function Assert([bool] $Condition, [string] $Message) { if (-not $Condition) { throw $Message } }
function Press([string] $Key) {
    $node = Node $Key
    Assert ($null -ne $node) "Missing control: $Key"
    if ($node.actions -contains 'scrollIntoView') { Invoke-MyGo @driver -Arguments @('act', "key=$Key", 'scrollIntoView', '--settle') | Out-Null }
    Invoke-MyGo @driver -Arguments @('press', "key=$Key", '--settle') | Out-Null
}
function Choice([string] $Key, [string] $Label) {
    Press $Key
    Invoke-MyGoLabel $driver $Label
}
function Capture([string] $Name) { Save-MyGoScreenshot $driver (Join-Path $Output ($Name + '.png')) }
function Pixel([string] $Path, [int] $X = 1300, [int] $Y = 200) {
    $image = [Drawing.Bitmap]::FromFile($Path)
    try { return $image.GetPixel($X, $Y).ToArgb() } finally { $image.Dispose() }
}
function Config { return Get-Content -Raw $configFile | ConvertFrom-Json }
function Import-Theme([string] $Text) {
    Press 'theme-import'
    Set-Clipboard -Value $Text
    Invoke-MyGo @driver -Arguments @('focus', 'key=theme-import-text', '--settle') | Out-Null
    Invoke-MyGo @driver -Arguments @('key', 'Ctrl+A', 'Ctrl+V', '--settle') | Out-Null
    Press 'theme-import-apply'
}
function Export-Theme {
    $script:clipboardTouched = $true
    Set-Clipboard -Value ([Guid]::NewGuid().ToString())
    Press 'theme-copy'
    $clock = [Diagnostics.Stopwatch]::StartNew()
    do {
        $text = [string](Get-Clipboard -Raw)
        if ($text.StartsWith('mcode-appearance-v1:', [StringComparison]::Ordinal)) { return $text }
        Start-Sleep -Milliseconds 50
    } while ($clock.ElapsedMilliseconds -lt 5000)
    throw 'Copy theme did not write compatible clipboard data.'
}
function Wait-Picker {
    $clock = [Diagnostics.Stopwatch]::StartNew()
    do {
        $node = Node 'wallpaper-add'
        if ($node -and $node.states -notcontains 'disabled') { return }
        Start-Sleep -Milliseconds 50
    } while ($clock.ElapsedMilliseconds -lt 5000)
    throw 'Wallpaper picker control remained missing or disabled.'
}
function Start-App {
    $exeName = [IO.Path]::GetFileNameWithoutExtension($Executable)
    if (Get-Process -Name $exeName -ErrorAction SilentlyContinue) { throw "Close the existing $exeName process before running this isolated test." }
    $env:MYGO_AUTOMATION = $socket
    $env:WAKANDA_PIG_CONFIG_DIR = $configDir
    $script:app = Start-Process -FilePath $Executable -PassThru -NoNewWindow
    try { $null = $app.Handle } catch { throw "Cannot access the isolated app process; it may have exited early: $_" }
    $ready = [Diagnostics.Stopwatch]::StartNew()
    do {
        $app.Refresh()
        Assert (-not $app.HasExited) 'The isolated app exited early. Another instance may own the executable lock.'
        Start-Sleep -Milliseconds 50
    } while ($app.MainWindowHandle -eq 0 -and $ready.ElapsedMilliseconds -lt 10000)
    Assert ($app.MainWindowHandle -ne 0) 'Native application did not open its window.'
    $script:sessionOpen = $true
    Invoke-MyGo @driver -Arguments @('open', '--socket', $socket) | Out-Null
    Invoke-MyGo @driver -Arguments @('wait') | Out-Null
    $app.Refresh()
    Assert (-not $app.HasExited) 'The isolated app exited during automation startup.'
}
function Stop-App {
    Invoke-MyGo @driver -Arguments @('press', 'key=window-close') | Out-Null
    Assert ($app.WaitForExit(5000)) 'Native application did not exit.'
    Assert ($app.ExitCode -eq 0) "Native application exited with code $($app.ExitCode)."
    Invoke-MyGo @driver -Arguments @('close') | Out-Null
    $script:sessionOpen = $false
    $app.Dispose()
    $script:app = $null
}
function Restore-Theme {
    if ($hadTheme) { $registry.SetValue('AppsUseLightTheme', $previousTheme, $previousKind) } else { $registry.DeleteValue('AppsUseLightTheme', $false) }
    if ($app -and -not $app.HasExited) { [AppearanceWindow]::ThemeChanged($app.Id) }
}
try {
    $createdConfig = $false
    New-Item -ItemType Directory -Path $configDir | Out-Null
    $createdConfig = $true
    Start-App
    $window = (Invoke-MyGo @driver -Arguments @('windows', '--json') | ConvertFrom-Json).windows[0]
    Assert ($window.kind -eq 'content') 'Expected a native MyGo content window.'
    Assert (@((Get-MyGoTree $driver).nodes | Where-Object { $_.webView }).Count -eq 0) 'A WebView is present.'
    Invoke-MyGo @driver -Arguments @('fill', 'key=draft', '设置检查保留草稿', '--settle') | Out-Null
    Press 'account-menu'
    Capture 'account-menu' | Out-Null
    Press 'account-设置'
    Capture 'settings-top' | Out-Null
    foreach ($id in @('general','appearance','voice','shortcuts','personalization','browser','plugins','skills','mcp','agents','models','hooks','usage','storage','connections','account','review','worktrees','archived')) {
        Assert ($null -ne (Node "settings-$id")) "Missing settings page: $id"
    }
    Assert ((Node 'settings-voice').label -ceq '语音') 'The microphone entry must be named 语音.'
    Assert ((Node 'settings-models').label -ceq '模型') 'The models entry must be named 模型.'
    Assert ($null -eq (Node 'settings-language')) 'The old language entry remains.'
    $tree = Get-MyGoTree $driver
    foreach ($group in @('偏好','Harness','管理','编码','归档')) {
        Assert (@($tree.nodes | Where-Object { $_.label -ceq $group -and $_.role -eq 'text' }).Count -eq 1) "Missing or duplicate settings group: $group"
    }
    $agents = (Node 'settings-agents').bounds
    $models = (Node 'settings-models').bounds
    $hooks = (Node 'settings-hooks').bounds
    Assert ($agents.y + $agents.height -le $models.y -and $models.y + $models.height -le $hooks.y) 'Models must appear between Agents and hooks.'
    Press 'settings-voice'
    Assert ($null -ne (Node 'settings-empty')) 'Voice must remain a placeholder.'
    Capture 'settings-voice' | Out-Null
    Press 'settings-models'
    foreach ($key in @('provider-add','models-import','catalog-refresh','image-models')) {
        Assert ($null -ne (Node $key)) "Missing model setting: $key"
    }
    Capture 'settings-models' | Out-Null
    Invoke-MyGo @driver -Arguments @('fill', 'key=settings-search', '偏好', '--settle') | Out-Null
    Assert ($null -ne (Node 'settings-voice') -and $null -eq (Node 'settings-plugins')) 'Preference group search did not filter navigation.'
    Invoke-MyGo @driver -Arguments @('fill', 'key=settings-search', 'hArNeSs', '--settle') | Out-Null
    Assert ($null -ne (Node 'settings-models') -and $null -eq (Node 'settings-voice') -and $null -eq (Node 'settings-usage')) 'Harness group search did not filter navigation.'
    Invoke-MyGo @driver -Arguments @('focus', 'key=settings-search', '--settle') | Out-Null
    Invoke-MyGo @driver -Arguments @('key', 'Ctrl+A', 'Backspace', '--settle') | Out-Null
    Press 'settings-appearance'
    foreach ($key in @('settings-view','window-close','theme-mode-system','settings-archived')) {
        $bounds = (Node $key).bounds
        Assert ($bounds.height -gt 0 -and $bounds.y -ge 0 -and $bounds.y + $bounds.height -le 899) "Control outside the window: $key"
    }
    Capture 'settings-top' | Out-Null
    foreach ($key in @('theme-pack','ui-font','accent-preset','color-foreground','color-background')) {
        Press $key
        Capture "control-$key" | Out-Null
        Invoke-MyGo @driver -Arguments @('key', 'Escape', '--settle') | Out-Null
    }
    Press 'settings-general'
    Assert ($null -ne (Node 'settings-empty')) 'Unimplemented settings must have an empty state.'
    Press 'settings-appearance'
    Press 'theme-mode-dark'
    Assert ((Pixel (Capture 'settings-dark')) -eq [Drawing.Color]::FromArgb(23,23,23).ToArgb()) 'Dark mode did not render.'
    Press 'settings-back'
    Assert ((Node 'draft').value -eq '设置检查保留草稿') 'Settings discarded the draft.'
    Assert ((Pixel (Capture 'home-dark')) -eq [Drawing.Color]::FromArgb(23,23,23).ToArgb()) 'Homepage ignored the dark theme.'
    Press 'model'
    Capture 'model-dark' | Out-Null
    Invoke-MyGo @driver -Arguments @('key', 'Escape', '--settle') | Out-Null
    Invoke-MyGo @driver -Arguments @('key', 'Ctrl+,', '--settle') | Out-Null
    Press 'theme-mode-system'
    if (-not $SkipSystemTheme) {
        $registry = [Microsoft.Win32.Registry]::CurrentUser.OpenSubKey('Software\Microsoft\Windows\CurrentVersion\Themes\Personalize', $true)
        if (-not $registry) { throw 'Cannot open Windows personalization settings. Use -SkipSystemTheme to omit this check.' }
        $hadTheme = $registry.GetValueNames() -contains 'AppsUseLightTheme'
        if ($hadTheme) {
            $previousKind = $registry.GetValueKind('AppsUseLightTheme')
            $previousTheme = $registry.GetValue('AppsUseLightTheme')
        }
        $themeTouched = $true
        foreach ($light in @(0, 1)) {
            $registry.SetValue('AppsUseLightTheme', $light, [Microsoft.Win32.RegistryValueKind]::DWord)
            [AppearanceWindow]::ThemeChanged($app.Id)
            Invoke-MyGo @driver -Arguments @('wait') | Out-Null
            $color = if ($light -eq 1) { [Drawing.Color]::White } else { [Drawing.Color]::FromArgb(23,23,23) }
            Assert ((Pixel (Capture "system-theme-$light")) -eq $color.ToArgb()) "System theme $light did not apply."
        }
        Restore-Theme
        $themeTouched = $false
    }
    Press 'theme-mode-light'
    Choice 'theme-pack' '暖陶'
    Assert ((Config).config.themePackId -eq 'warm-terracotta') 'Theme pack was not saved.'
    Choice 'theme-pack' '默认'
    Choice 'ui-font' 'Avenir'
    Choice 'ui-size' '大号'
    Choice 'code-font' 'JetBrains Mono'
    Choice 'code-size' '超大号'
    foreach ($key in @('chat-width','contrast')) {
        Press $key
        Invoke-MyGo @driver -Arguments @('focus', "key=$key", '--settle') | Out-Null
        Invoke-MyGo @driver -Arguments @('key', 'End', '--settle') | Out-Null
    }
    Choice 'accent-preset' '紫色'
    Press 'color-background'
    Assert ($null -ne (Node 'color-spectrum') -and $null -ne (Node 'color-hue')) 'RGB editor is missing the saturation/brightness plane or hue strip.'
    foreach ($i in 0..2) {
        Assert ($null -ne (Node "color-channel-$i")) "RGB editor is missing numeric channel $i."
    }
    Invoke-MyGo @driver -Arguments @('focus', 'key=color-spectrum', '--settle') | Out-Null
    Invoke-MyGo @driver -Arguments @('key', 'Right', '--settle') | Out-Null
    Assert ((Config).config.appearance.colors.light.background -eq '#FFFCFC') 'Saturation keyboard input did not apply the expected RGB color.'
    Invoke-MyGo @driver -Arguments @('focus', 'key=color-hue', '--settle') | Out-Null
    Invoke-MyGo @driver -Arguments @('key', 'Right', '--settle') | Out-Null
    Assert ((Node 'color-hue').now -eq 359) 'Hue keyboard input did not follow the visible strip.'
    Invoke-MyGo @driver -Arguments @('act', 'key=color-hue', 'increment', '--settle') | Out-Null
    Assert ((Node 'color-hue').now -eq 360) 'Accessible increment must increase the hue value.'
    Invoke-MyGo @driver -Arguments @('act', 'key=color-hue', 'decrement', '--settle') | Out-Null
    Assert ((Node 'color-hue').now -eq 359) 'Accessible decrement must decrease the hue value.'
    Press 'color-format'
    $hex = @((Get-MyGoTree $driver).nodes | Where-Object { $_.label -eq 'Hex' })[0]
    Assert ($null -ne $hex) 'Native color editor has no Hex input.'
    Invoke-MyGo @driver -Arguments @('fill', ('id=' + $hex.id), '#E8EEF4', '--settle') | Out-Null
    Invoke-MyGo @driver -Arguments @('key', 'Enter', 'Escape', '--settle') | Out-Null
    Assert ((Node 'color-background').value -eq '#e8eef4') 'Hex color did not apply.'
    try { $clipboardSafe = Backup-Clipboard } catch { Write-Warning "Clipboard snapshot unavailable: $_" }
    if ($clipboardSafe) {
        $exported = Export-Theme
        $config = $exported.Substring('mcode-appearance-v1:'.Length) | ConvertFrom-Json
        Assert ($config.typography.uiBaseFontSize -eq 15 -and $config.typography.codeFontSize -eq 17 -and $config.appearance.codeFontFamily -eq 'jetbrains-mono' -and $config.appearance.chatContentWidth -eq 100 -and $config.appearance.contrast -eq 100 -and $config.appearance.colors.light.accent -eq '#A855F7') 'Export does not contain the chosen preferences.'
        Import-Theme 'mcode-appearance-v1:{"version":99}'
        Assert ($null -ne (Node 'theme-import-text')) 'Invalid import closed the dialog.'
        Assert ((Node 'theme-import-error').label -like '导入失败：*') 'Invalid import omitted its error.'
        Assert ((Config).config.typography.uiBaseFontSize -eq 15) 'Invalid import changed stored preferences.'
        Capture 'invalid-import' | Out-Null
        Press 'theme-import-cancel'
        $fixture = (Get-Content -Raw "$PSScriptRoot\..\internal\appearance\testdata\minimax-appearance-default.txt").Trim()
        Import-Theme $fixture
        Assert ((Config).config.theme -eq 'system' -and (Config).config.typography.uiBaseFontSize -eq 14) 'MiniMax theme fixture was not applied.'
        Import-Theme (Get-Content -Raw "$PSScriptRoot\..\internal\appearance\testdata\minimax-appearance-nondefault.txt").Trim()
        Assert ((Config).config.themePackId -eq 'warm-terracotta' -and (Config).config.appearance.chatContentWidth -eq 52) 'MiniMax nondefault fixture was not applied.'
        Import-Theme $exported
        Assert ((Pixel (Capture 'settings-custom')) -eq [Drawing.Color]::FromArgb(232,238,244).ToArgb()) 'Imported background did not render.'
    } else { Write-Warning 'Skipping clipboard checks to preserve the current clipboard formats.' }
    Press 'reset-background'
    Assert ((Node 'color-background').value -eq '#ffffff') 'Reset background did not restore the theme color.'
    Press 'wallpaper-add'
    [MyGoPicker]::Click([MyGoPicker]::Dialog($app.Id, '选择壁纸'), 2)
    Wait-Picker
    Assert ($null -eq (Node 'wallpaper-remove')) 'Cancel created a wallpaper.'
    foreach ($size in @(64,1024)) {
        $height = if ($size -eq 1024) { 576 } else { 64 }
        $bitmap = New-Object Drawing.Bitmap($size, $height)
        $graphics = [Drawing.Graphics]::FromImage($bitmap)
        try { $graphics.Clear([Drawing.Color]::FromArgb(232,131,150)); $bitmap.Save((Join-Path $Output "wallpaper-$size.png"), [Drawing.Imaging.ImageFormat]::Png) } finally { $graphics.Dispose(); $bitmap.Dispose() }
        Press 'wallpaper-add'
        [MyGoPicker]::Choose([MyGoPicker]::Dialog($app.Id, '选择壁纸'), 1148, (Join-Path $Output "wallpaper-$size.png"))
        Wait-Picker
        if ($size -eq 64) { Assert ($null -eq (Node 'wallpaper-remove')) 'Undersized wallpaper was accepted.' }
    }
    Assert ($null -ne (Node 'wallpaper-remove')) 'Valid native wallpaper selection did not apply.'
    Assert ((Config).wallpaper.StartsWith($configDir)) 'Wallpaper was not copied into the isolated configuration directory.'
    if ($clipboardSafe) { Assert ((Export-Theme) -notmatch 'wallpaper|config-') 'Export leaked a local wallpaper path.' }
    Press 'settings-back'
    Assert ((Pixel (Capture 'home-wallpaper')) -eq [Drawing.Color]::FromArgb(232,131,150).ToArgb()) 'Wallpaper did not render on the homepage.'
    $saved = Get-Content -Raw $configFile
    Stop-App
    Start-App
    Assert ((Pixel (Capture 'home-restarted')) -eq [Drawing.Color]::FromArgb(232,131,150).ToArgb()) 'Wallpaper was lost after restart.'
    Assert ((Get-Content -Raw $configFile) -eq $saved) 'Startup changed saved preferences.'
    Invoke-MyGo @driver -Arguments @('key', 'Ctrl+,', '--settle') | Out-Null
    if ($clipboardSafe) {
        $restored = Export-Theme
        Assert ($restored -eq $exported.Replace('"background":"#E8EEF4"', '"background":null')) 'Theme was not restored after restart.'
    }
    Press 'wallpaper-remove'
    Assert (-not (Config).wallpaper) 'Wallpaper removal was not saved.'
    if ($clipboardSafe) { Import-Theme $fixture }
    Assert ([AppearanceWindow]::SetWindowPos($app.MainWindowHandle, [IntPtr]::Zero, 0, 0, 900, 620, 0x6)) 'Cannot resize native window.'
    Invoke-MyGo @driver -Arguments @('wait') | Out-Null
    foreach ($key in @('settings-view','window-close','theme-mode-system','settings-back')) {
        $bounds = (Node $key).bounds
        Assert ($bounds.y -ge 0 -and $bounds.x -ge 0 -and $bounds.x + $bounds.width -le 901 -and $bounds.y + $bounds.height -le 621) "Control outside minimum window: $key"
    }
    Invoke-MyGo @driver -Arguments @('act', 'key=theme-mode-light', 'scrollIntoView', '--settle') | Out-Null
    Capture 'settings-minimum' | Out-Null
    Invoke-MyGo @driver -Arguments @('act', 'key=theme-copy', 'scrollIntoView', '--settle') | Out-Null
    Capture 'settings-minimum-lower' | Out-Null
    Invoke-MyGo @driver -Arguments @('pointer', 'move', 'key=settings-navigation', '--settle') | Out-Null
    $nav = (Node 'settings-navigation').bounds
    $image = [Drawing.Bitmap]::FromFile((Capture 'navigation-no-scrollbar'))
    try {
        for ($y = [int]$nav.y + 4; $y -lt [int]($nav.y + $nav.height) - 1; $y++) {
            $edge = $image.GetPixel([int]($nav.x + $nav.width) - 6, $y).ToArgb()
            $background = $image.GetPixel([int]$nav.x + 1, $y).ToArgb()
            Assert ($edge -eq $background) "Navigation scrollbar is visible at row $y."
        }
    } finally { $image.Dispose() }
    Invoke-MyGo @driver -Arguments @('wheel', 'key=settings-navigation', '0', '1000', '--settle') | Out-Null
    $archived = (Node 'settings-archived').bounds
    Assert ($archived.height -gt 0 -and $archived.y -ge $nav.y -and $archived.y + $archived.height -le $nav.y + $nav.height) 'Wheel scrolling did not reveal the archived entry.'
    Press 'settings-archived'
    Assert ($null -ne (Node 'settings-empty')) 'The scrolled archived entry could not be selected.'
    Capture 'navigation-scrolled' | Out-Null
    Stop-App
    $systemResult = if ($SkipSystemTheme) { 'system change skipped' } else { 'Windows light/dark change verified and restored' }
} finally {
    $failures = @()
    foreach ($cleanup in @(
        { if ($themeTouched) { Restore-Theme } },
        { if ($registry) { $registry.Dispose() } },
        {
            if ($app -and -not $app.HasExited) {
                try { [void]$app.CloseMainWindow() } finally {
                    if (-not $app.WaitForExit(5000)) { $app.Kill(); if (-not $app.WaitForExit(5000)) { throw 'Test process is still running.' } }
                }
            }
        },
        { if ($sessionOpen) { Invoke-MyGo @driver -Arguments @('close') | Out-Null } },
        { $env:MYGO_AUTOMATION = $previousSocket },
        { $env:WAKANDA_PIG_CONFIG_DIR = $previousConfig },
        {
            if ($clipboardTouched) {
                if ($backup.GetFormats($false).Length) { [Windows.Forms.Clipboard]::SetDataObject($backup, $true, 10, 100) }
                else { [Windows.Forms.Clipboard]::Clear() }
            }
        },
        { if (($null -eq $app -or $app.HasExited) -and $createdConfig) { Remove-Item -LiteralPath $configDir -Recurse -Force } }
    )) {
        try { & $cleanup } catch { $failures += $_.Exception.Message; Write-Warning "Cleanup failed: $_" }
    }
    if ($failures.Count) { throw "Appearance smoke cleanup failed: $($failures -join '; ')" }
}
$clipboardResult = if ($clipboardSafe) { 'clipboard import/export and invalid import verified' } else { 'clipboard tests skipped' }
"PASS: native navigation, theme/font/size/width/contrast/color controls, native wallpaper cancel/rejection/selection, restart persistence, minimum window. $systemResult; $clipboardResult."
"Evidence: $Output"
