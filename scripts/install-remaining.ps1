#requires -RunAsAdministrator
<#
.SYNOPSIS
    Install remaining tools (Go env vars + Docker Desktop)
.DESCRIPTION
    Run as Administrator:
    1. Configure Go environment variables (Machine scope)
    2. Install Docker Desktop to D drive
    3. Enable WSL2 Windows features
.NOTES
    Go zip already extracted to D:\dev\go (done)
    Docker installer at: E:\ai-agent\projects\duiyou\scripts\downloads\Docker Desktop Installer.exe
#>

$ErrorActionPreference = "Continue"
$LogFile = "$PSScriptRoot\install-remaining.log"

function Write-Log {
    param([string]$Msg, [string]$Level = "INFO")
    $time = Get-Date -Format "yyyy-MM-dd HH:mm:ss"
    $line = "[$time][$Level] $Msg"
    Write-Host $line
    Add-Content -Path $LogFile -Value $line -Encoding UTF8
}

function Test-Admin {
    $current = [Security.Principal.WindowsIdentity]::GetCurrent()
    $principal = New-Object Security.Principal.WindowsPrincipal($current)
    return $principal.IsInRole([Security.Principal.WindowsBuiltinRole]::Administrator)
}

Write-Log "=== install-remaining start ==="

if (-not (Test-Admin)) {
    Write-Log "ERROR: Must run as Administrator" "ERROR"
    Write-Host "Right-click PowerShell -> 'Run as Administrator' -> re-run this script" -ForegroundColor Red
    exit 1
}

# ============ 1. Configure Go environment variables ============
Write-Log "--- Configure Go environment variables ---"
$goDir = "D:\dev\go"

if (-not (Test-Path "$goDir\bin\go.exe")) {
    Write-Log "ERROR: Go not found at $goDir\bin\go.exe" "ERROR"
    Write-Log "Please extract go1.23.3.windows-amd64.zip to D:\dev first" "ERROR"
} else {
    try {
        [Environment]::SetEnvironmentVariable("GOROOT", $goDir, "Machine")
        [Environment]::SetEnvironmentVariable("GOPATH", "D:\dev\gopath", "Machine")
        [Environment]::SetEnvironmentVariable("GOPROXY", "https://goproxy.cn,direct", "Machine")
        [Environment]::SetEnvironmentVariable("GO111MODULE", "on", "Machine")
        Write-Log "Set GOROOT=$goDir"
        Write-Log "Set GOPATH=D:\dev\gopath"
        Write-Log "Set GOPROXY=https://goproxy.cn,direct"
        Write-Log "Set GO111MODULE=on"

        # Add to PATH
        $machinePath = [Environment]::GetEnvironmentVariable("Path", "Machine")
        if ($machinePath -notlike "*$goDir\bin*") {
            $newPath = "$machinePath;$goDir\bin"
            [Environment]::SetEnvironmentVariable("Path", $newPath, "Machine")
            Write-Log "PATH added: $goDir\bin"
        } else {
            Write-Log "PATH already has: $goDir\bin"
        }

        # Create GOPATH directory
        if (-not (Test-Path "D:\dev\gopath")) {
            New-Item -ItemType Directory -Path "D:\dev\gopath" -Force | Out-Null
            Write-Log "Created GOPATH dir: D:\dev\gopath"
        }

        # Verify
        $env:GOROOT = $goDir
        $env:GOPATH = "D:\dev\gopath"
        $env:GOPROXY = "https://goproxy.cn,direct"
        $env:Path = "$machinePath;$goDir\bin"
        Write-Log "Go version: $(& "$goDir\bin\go.exe" version)"
        Write-Log "Go env GOROOT: $(& "$goDir\bin\go.exe" env GOROOT)"
        Write-Log "Go env GOPATH: $(& "$goDir\bin\go.exe" env GOPATH)"
        Write-Log "Go env GOPROXY: $(& "$goDir\bin\go.exe" env GOPROXY)"
    } catch {
        Write-Log "Go env config failed: $_" "ERROR"
    }
}

# ============ 2. Install Docker Desktop ============
Write-Log "--- Install Docker Desktop ---"
$dockerInstaller = "E:\ai-agent\projects\duiyou\scripts\downloads\Docker Desktop Installer.exe"
$dockerDir = "D:\Program Files\Docker\Docker"

if (Get-Command docker -ErrorAction SilentlyContinue) {
    Write-Log "Docker already installed, skip"
} elseif (-not (Test-Path $dockerInstaller)) {
    Write-Log "ERROR: Docker installer not found at $dockerInstaller" "ERROR"
} else {
    try {
        Write-Log "Silent install Docker to D drive (may take 3-5 min)..."
        $installArgs = @(
            "install",
            "--quiet",
            "--accept-license",
            "--installation-dir=$dockerDir",
            "--wsl-default-data-root=D:\dev\DockerData",
            "--windows-containers-default-data-root=D:\dev\DockerData\win-containers"
        )
        $proc = Start-Process -FilePath $dockerInstaller -ArgumentList $installArgs -Wait -PassThru
        Write-Log "Docker install exit code: $($proc.ExitCode)"

        if ($proc.ExitCode -eq 0) {
            Write-Log "Docker Desktop installed successfully"
            Write-Log "  Program: $dockerDir"
            Write-Log "  WSL data: D:\dev\DockerData"
        } else {
            Write-Log "Docker install may have failed (exit=$($proc.ExitCode))" "WARN"
            Write-Log "Check if Docker Desktop is installed manually" "WARN"
        }
    } catch {
        Write-Log "Docker install failed: $_" "ERROR"
    }
}

# ============ 3. Enable WSL2 Windows features ============
Write-Log "--- Enable WSL2 Windows features ---"
try {
    Write-Log "Enabling Microsoft-Windows-Subsystem-Linux..."
    $result1 = dism.exe /online /enable-feature /featurename:Microsoft-Windows-Subsystem-Linux /all /norestart 2>&1
    Write-Log "WSL feature: $result1"

    Write-Log "Enabling VirtualMachinePlatform..."
    $result2 = dism.exe /online /enable-feature /featurename:VirtualMachinePlatform /all /norestart 2>&1
    Write-Log "VMPlatform feature: $result2"

    Write-Log "WSL2 features enabled (need reboot to take effect)"
} catch {
    Write-Log "Enable WSL2 features failed: $_" "ERROR"
}

# ============ 4. Summary ============
Write-Log ""
Write-Log "=== install-remaining done ==="
Write-Log "Log: $LogFile"
Write-Host ""
Write-Host "================================================" -ForegroundColor Green
Write-Host "Install done! Next steps:" -ForegroundColor Green
Write-Host "1. REBOOT computer (required for WSL2 features)" -ForegroundColor Yellow
Write-Host "2. After reboot, open PowerShell and verify:" -ForegroundColor Green
Write-Host "   go version" -ForegroundColor Yellow
Write-Host "   docker --version" -ForegroundColor Yellow
Write-Host "   flutter doctor" -ForegroundColor Yellow
Write-Host "   wsl --list --verbose" -ForegroundColor Yellow
Write-Host "3. Launch Docker Desktop from Start Menu (first time setup)" -ForegroundColor Green
Write-Host "4. If WSL2 Ubuntu not auto-installed, run:" -ForegroundColor Green
Write-Host "   wsl --install -d Ubuntu --no-launch" -ForegroundColor Yellow
Write-Host "================================================" -ForegroundColor Green
