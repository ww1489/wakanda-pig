function Resolve-MyGoClient([string] $Client) {
    if ($Client) { return (Get-Command $Client -CommandType Application -ErrorAction Stop).Source }
    $command = Get-Command mygo-automation.exe -CommandType Application -ErrorAction SilentlyContinue | Select-Object -First 1
    if ($command) { return $command.Source }
    $paths = go env -json GOBIN GOPATH | ConvertFrom-Json
    if ($LASTEXITCODE -ne 0) { throw 'Cannot resolve Go installation directory. Supply -Client.' }
    $bin = $paths.GOBIN
    if (-not $bin) { $bin = Join-Path ($paths.GOPATH.Split(';')[0]) 'bin' }
    $path = Join-Path $bin 'mygo-automation.exe'
    if (-not (Test-Path -LiteralPath $path -PathType Leaf)) { throw "Cannot find $path. Install mygo-automation or supply -Client." }
    return $path
}
function Invoke-MyGo([string] $Client, [string] $Session, [string[]] $Arguments) {
    if ($PSVersionTable.PSVersion -ge [version]'7.3') { $PSNativeCommandArgumentPassing = 'Standard' }
    $result = & $Client @Arguments --session $Session
    if ($LASTEXITCODE -ne 0) { throw "Automation failed ($LASTEXITCODE): $($Arguments -join ' ')" }
    return $result
}
function Get-MyGoTree($Driver) { Invoke-MyGo @Driver -Arguments @('snapshot','--json') | ConvertFrom-Json }
function Get-MyGoNode($Driver, [string] $Key) { (Get-MyGoTree $Driver).nodes | Where-Object key -eq $Key | Select-Object -First 1 }
function Invoke-MyGoLabel($Driver, [string] $Label) {
    $nodes = @((Get-MyGoTree $Driver).nodes | Where-Object { $_.label -eq $Label -and $_.actions -contains 'press' })
    if ($nodes.Count -ne 1) { throw "Expected exactly one pressable element: $Label" }
    Invoke-MyGo @Driver -Arguments @('press', ('id=' + $nodes[0].id), '--settle') | Out-Null
}
function Save-MyGoScreenshot($Driver, [string] $Path, [switch] $Wait) {
    if ($Wait) { Invoke-MyGo @Driver -Arguments @('wait') | Out-Null }
    Invoke-MyGo @Driver -Arguments @('screenshot', $Path) | Out-Null
    return $Path
}
function Get-MyGoProcess([string] $Title, [int] $ProcessId, [string] $Socket) {
    $candidates = if ($ProcessId) { Get-Process -Id $ProcessId -ErrorAction Stop } else { Get-Process }
    $windows = @($candidates | Where-Object { $_.MainWindowHandle -ne 0 -and $_.MainWindowTitle -ceq $Title })
    if ($windows.Count -ne 1) { throw "Expected one process with window title '$Title'; found $($windows.Count). Supply the socket owner's -ProcessId." }
    if ($Socket.StartsWith('tcp:') -or -not ('System.Net.Sockets.UnixDomainSocketEndPoint' -as [type])) {
        if (-not $ProcessId) { throw 'Supply the socket owner with -ProcessId when the local socket peer cannot be queried.' }
    } else {
        $peer = [Net.Sockets.Socket]::new([Net.Sockets.AddressFamily]::Unix, [Net.Sockets.SocketType]::Stream, [Net.Sockets.ProtocolType]::Unspecified)
        try {
            $peer.Connect([Net.Sockets.UnixDomainSocketEndPoint]::new($Socket))
            $bytes = New-Object byte[] 4
            # Windows afunix.h: SIO_AF_UNIX_GETPEERPID = _WSAIOR(IOC_VENDOR, 256).
            # Windows fills the buffer but reports 0 bytes, so read the PID itself.
            [void]$peer.IOControl(0x58000100, $null, $bytes)
            $owner = [BitConverter]::ToUInt32($bytes, 0)
            if ($owner -eq 0) { throw 'Cannot determine the automation socket owner. Supply -ProcessId.' }
            if ($owner -ne $windows[0].Id) { throw "Selected window belongs to process $($windows[0].Id), but the automation socket belongs to $owner." }
        } finally { $peer.Dispose() }
    }
    return $windows[0]
}
function Initialize-MyGoPicker {
    if ('MyGoPicker' -as [type]) { return }
    Add-Type @'
using System;
using System.Diagnostics;
using System.Runtime.InteropServices;
using System.Text;
public static class MyGoPicker {
    delegate bool Callback(IntPtr h, IntPtr p);
    [DllImport("user32.dll")] static extern bool EnumWindows(Callback cb, IntPtr p);
    [DllImport("user32.dll")] static extern bool EnumChildWindows(IntPtr h, Callback cb, IntPtr p);
    [DllImport("user32.dll")] static extern uint GetWindowThreadProcessId(IntPtr h, out uint pid);
    [DllImport("user32.dll")] static extern int GetDlgCtrlID(IntPtr h);
    [DllImport("user32.dll")] static extern bool IsWindowVisible(IntPtr h);
    [DllImport("user32.dll", CharSet=CharSet.Unicode)] static extern int GetWindowText(IntPtr h, StringBuilder s, int n);
    [DllImport("user32.dll", CharSet=CharSet.Unicode)] static extern int GetClassName(IntPtr h, StringBuilder s, int n);
    [DllImport("user32.dll", CharSet=CharSet.Unicode)] static extern IntPtr SendMessage(IntPtr h, uint m, IntPtr w, string s);
    [DllImport("user32.dll")] static extern bool PostMessage(IntPtr h, uint m, IntPtr w, IntPtr l);
    static string Class(IntPtr h) { var s = new StringBuilder(64); GetClassName(h,s,s.Capacity); return s.ToString(); }
    public static IntPtr Dialog(uint process, string title) {
        var clock = Stopwatch.StartNew();
        while (clock.ElapsedMilliseconds < 5000) {
            IntPtr found = IntPtr.Zero;
            EnumWindows(delegate(IntPtr h, IntPtr p) {
                uint pid; GetWindowThreadProcessId(h, out pid);
                if (pid != process || !IsWindowVisible(h) || Class(h) != "#32770") return true;
                var s = new StringBuilder(256); GetWindowText(h,s,s.Capacity);
                if (s.ToString() != title) return true;
                found = h; return false;
            }, IntPtr.Zero);
            if (found != IntPtr.Zero) return found;
            System.Threading.Thread.Sleep(40);
        }
        throw new Exception("Picker did not open: " + title);
    }
    static IntPtr Control(IntPtr dialog, int id, string cls) {
        IntPtr found = IntPtr.Zero;
        EnumChildWindows(dialog, delegate(IntPtr h, IntPtr p) {
            if (GetDlgCtrlID(h) != id || Class(h) != cls) return true;
            found = h; return false;
        }, IntPtr.Zero);
        if (found == IntPtr.Zero) throw new Exception("Missing picker control: " + id);
        return found;
    }
    public static void Click(IntPtr dialog, int id) {
        if (!PostMessage(Control(dialog,id,"Button"), 0xF5, IntPtr.Zero, IntPtr.Zero)) throw new Exception("Cannot click picker button.");
    }
    public static void Choose(IntPtr dialog, int edit, string path) {
        if (SendMessage(Control(dialog,edit,"Edit"), 0xC, IntPtr.Zero, path) == IntPtr.Zero) throw new Exception("Cannot set picker path.");
        Click(dialog,1);
    }
}
'@
}
Export-ModuleMember -Function Resolve-MyGoClient,Invoke-MyGo,Get-MyGoTree,Get-MyGoNode,Invoke-MyGoLabel,Save-MyGoScreenshot,Get-MyGoProcess,Initialize-MyGoPicker
