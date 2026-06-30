#requires -RunAsAdministrator
<#
.SYNOPSIS
    duiyou toolchain installer (all on D drive)
.DESCRIPTION
    Install to D drive:
    - Go 1.23.3              -> D:\dev\go
    - Flutter (stable)        -> D:\dev\flutter
    - Docker Desktop          -> D:\Program Files\Docker\Docker
    - Docker WSL data         -> D:\dev\DockerData
    - WSL2 Ubuntu             -> D:\dev\WSL\Ubuntu
    - GOPATH                  -> D:\dev\gopath
.NOTES
    Must run as Administrator
    Right-click PowerShell -> "Run as Administrator" -> cd to script dir -> .\install-toolchain.ps1
#>

$ErrorActionPreference = "Continue"  # 单步失败不终止，每步独立 try/catch
$LogFile = "$PSScriptRoot\install-toolchain.log"
$InstallRoot = "D:\dev"
$GoDir = "$InstallRoot\go"
$FlutterDir = "$InstallRoot\flutter"
$DockerDir = "D:\Program Files\Docker\Docker"

# 代理配置：从 git 全局配置读取（已确认可用）
$ProxyUrl = git config --global --get http.proxy
if (-not $ProxyUrl) { $ProxyUrl = "http://127.0.0.1:7890" }
Write-Log "Using proxy: $ProxyUrl"

function Invoke-Download {
    param([string]$Url, [string]$OutFile, [int]$Timeout = 300)
    # 显式指定代理，避免系统代理不稳定
    Invoke-WebRequest -Uri $Url -OutFile $OutFile -UseBasicParsing -TimeoutSec $Timeout -Proxy $ProxyUrl
}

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

function Add-Path {
    param([string]$PathToAdd)
    $currentPath = [Environment]::GetEnvironmentVariable("Path", "Machine")
    if ($currentPath -notlike "*$PathToAdd*") {
        $newPath = "$currentPath;$PathToAdd"
        [Environment]::SetEnvironmentVariable("Path", $newPath, "Machine")
        Write-Log "PATH added: $PathToAdd"
    } else {
        Write-Log "PATH already exists: $PathToAdd"
    }
}

# ============ 0. Pre-check ============
Write-Log "=== duiyou toolchain install start ==="

if (-not (Test-Admin)) {
    Write-Log "ERROR: Must run as Administrator" "ERROR"
    Write-Host "Please right-click PowerShell -> 'Run as Administrator' -> re-run this script" -ForegroundColor Red
    exit 1
}

if (-not (Test-Path $InstallRoot)) {
    New-Item -ItemType Directory -Path $InstallRoot -Force | Out-Null
    Write-Log "Created install root: $InstallRoot"
}

# ============ 1. Install Go 1.23.3 ============
function Install-Go {
    Write-Log "--- Install Go (D drive) ---"
    $goVersion = "1.23.3"
    $goZip = "$env:TEMP\go$goVersion.windows-amd64.zip"
    # 主源：go.dev 官方（代理可达）
    $goUrl = "https://go.dev/dl/go$goVersion.windows-amd64.zip"
    # 备源：golang.google.cn
    $goMirrorUrl = "https://golang.google.cn/dl/go$goVersion.windows-amd64.zip"

    if (Test-Path "$GoDir\bin\go.exe") {
        Write-Log "Go already exists at $GoDir, skip"
        Add-Path "$GoDir\bin"
        return
    }

    Write-Log "Downloading Go $goVersion (zip, ~70MB) via proxy..."
    $downloaded = $false
    # 源1: go.dev 官方（代理可达）
    try {
        Invoke-Download -Url $goUrl -OutFile $goZip -Timeout 120
        $downloaded = $true
        Write-Log "Downloaded from go.dev"
    } catch {
        Write-Log "go.dev failed: $_" "WARN"
    }
    # 源2: golang.google.cn
    if (-not $downloaded) {
        try {
            Invoke-Download -Url $goMirrorUrl -OutFile $goZip -Timeout 120
            $downloaded = $true
            Write-Log "Downloaded from golang.google.cn"
        } catch {
            Write-Log "golang.google.cn failed: $_" "WARN"
        }
    }

    if ($downloaded) {
        try {
            Write-Log "Extracting to $GoDir ..."
            Expand-Archive -Path $goZip -DestinationPath $InstallRoot -Force
            Add-Path "$GoDir\bin"
            [Environment]::SetEnvironmentVariable("GOROOT", $GoDir, "Machine")
            [Environment]::SetEnvironmentVariable("GOPATH", "$InstallRoot\gopath", "Machine")
            # 配置 Go 国内代理
            [Environment]::SetEnvironmentVariable("GOPROXY", "https://goproxy.cn,direct", "Machine")
            [Environment]::SetEnvironmentVariable("GO111MODULE", "on", "Machine")
            Write-Log "Go installed: $GoDir"
            Write-Log "GOROOT=$GoDir, GOPATH=$InstallRoot\gopath, GOPROXY=https://goproxy.cn"
            Remove-Item $goZip -Force -ErrorAction SilentlyContinue
        } catch {
            Write-Log "Go extract failed: $_" "ERROR"
        }
    } else {
        Write-Log "All Go mirrors failed" "ERROR"
        Write-Log "Manual download from: https://studygolang.com/dl" "ERROR"
    }
}

# ============ 2. Install Flutter ============
function Install-Flutter {
    Write-Log "--- Install Flutter (D drive) ---"

    if (Test-Path "$FlutterDir\bin\flutter.bat") {
        Write-Log "Flutter already exists at $FlutterDir, skip"
        Add-Path "$FlutterDir\bin"
        return
    }

    # 清理之前git clone失败留下的空目录
    if (Test-Path $FlutterDir) {
        Remove-Item -Path $FlutterDir -Recurse -Force -ErrorAction SilentlyContinue
    }

    if (Get-Command git -ErrorAction SilentlyContinue) {
        Write-Log "git clone Flutter (stable) from github to $FlutterDir ..."
        $cloneOk = $false
        try {
            # github 官方源（git config 已设代理）
            git clone --branch stable --depth 1 https://github.com/flutter/flutter.git $FlutterDir 2>&1 | ForEach-Object { Write-Log $_ }
            if (Test-Path "$FlutterDir\bin\flutter.bat") { $cloneOk = $true }
        } catch {
            Write-Log "git clone github failed: $_" "WARN"
        }
        if (-not $cloneOk) {
            Write-Log "Try gitee mirror ..." "WARN"
            if (Test-Path $FlutterDir) { Remove-Item -Path $FlutterDir -Recurse -Force -ErrorAction SilentlyContinue }
            try {
                git clone --branch stable --depth 1 https://gitee.com/mirrors/Flutter.git $FlutterDir 2>&1 | ForEach-Object { Write-Log $_ }
                if (Test-Path "$FlutterDir\bin\flutter.bat") { $cloneOk = $true }
            } catch {
                Write-Log "git clone gitee failed: $_" "WARN"
            }
        }
        if (-not $cloneOk) {
            Write-Log "All git clone failed, try zip" "WARN"
            Install-FlutterZip
        }
    } else {
        Write-Log "git not installed, use zip download"
        Install-FlutterZip
    }

    if (Test-Path "$FlutterDir\bin\flutter.bat") {
        Add-Path "$FlutterDir\bin"
        Write-Log "Flutter installed: $FlutterDir"
    } else {
        Write-Log "Flutter install failed - bin/flutter.bat not found" "ERROR"
    }
}

function Install-FlutterZip {
    $flutterZip = "$env:TEMP\flutter_windows.zip"
    # 清华镜像
    $flutterUrl = "https://mirrors.tuna.tsinghua.edu.cn/flutter/flutter_infra/releases/stable/windows/flutter_windows_3.24.5-stable.zip"
    Write-Log "Download Flutter zip (~1GB) from Tsinghua mirror ..."
    try {
        Invoke-Download -Url $flutterUrl -OutFile $flutterZip -Timeout 600
        Write-Log "Extracting..."
        Expand-Archive -Path $flutterZip -DestinationPath $InstallRoot -Force
        Remove-Item $flutterZip -Force -ErrorAction SilentlyContinue
    } catch {
        Write-Log "Flutter zip download failed: $_" "ERROR"
        Write-Log "Manual: https://mirrors.tuna.tsinghua.edu.cn/flutter/" "ERROR"
    }
}

# ============ 3. Install Docker Desktop ============
function Install-Docker {
    Write-Log "--- Install Docker Desktop (D drive) ---"

    if (Get-Command docker -ErrorAction SilentlyContinue) {
        Write-Log "Docker already installed, skip"
        return
    }

    $dockerInstaller = "$env:TEMP\DockerDesktopInstaller.exe"
    # 主源：Docker 官方（代理可达）
    $dockerUrl = "https://desktop.docker.com/win/main/amd64/Docker%20Desktop%20Installer.exe"

    Write-Log "Download Docker Desktop (~500MB) via proxy..."
    $downloaded = $false
    try {
        Invoke-Download -Url $dockerUrl -OutFile $dockerInstaller -Timeout 600
        $downloaded = $true
        Write-Log "Downloaded from docker.com"
    } catch {
        Write-Log "Docker official failed: $_" "WARN"
    }

    if ($downloaded) {
        try {
            Write-Log "Silent install to D drive..."
            $installArgs = @(
                "install",
                "--quiet",
                "--accept-license",
                "--installation-dir=$DockerDir",
                "--wsl-default-data-root=$InstallRoot\DockerData",
                "--windows-containers-default-data-root=$InstallRoot\DockerData\win-containers"
            )
            Start-Process -FilePath $dockerInstaller -ArgumentList $installArgs -Wait
            Write-Log "Docker Desktop installed"
            Write-Log "  Program dir: $DockerDir"
            Write-Log "  WSL data dir: $InstallRoot\DockerData"
            Remove-Item $dockerInstaller -Force -ErrorAction SilentlyContinue
        } catch {
            Write-Log "Docker install failed: $_" "ERROR"
        }
    } else {
        Write-Log "All Docker sources failed" "ERROR"
        Write-Log "Manual: https://docs.docker.com/desktop/install/windows-install/" "ERROR"
    }
}

# ============ 4. Install WSL2 Ubuntu (migrate to D drive) ============
function Install-WSL2 {
    Write-Log "--- Config WSL2 (Ubuntu to D drive) ---"

    $wslDataDir = "$InstallRoot\WSL\Ubuntu"
    if (-not (Test-Path $wslDataDir)) {
        New-Item -ItemType Directory -Path $wslDataDir -Force | Out-Null
    }

    # 检查是否已有 Ubuntu
    $wslList = wsl --list --quiet 2>$null
    if ($wslList) {
        $wslListStr = $wslList -join " "
        if ($wslListStr.Contains("Ubuntu")) {
            Write-Log "WSL already has Ubuntu, skip"
            return
        }
    }

    # 检查 WSL 是否启用
    $wslStatus = wsl --status 2>&1
    Write-Log "WSL status: $wslStatus"

    Write-Log "Install Ubuntu via wsl --install (default C drive first)..."
    try {
        wsl --install -d Ubuntu --no-launch
        Write-Log "Ubuntu installed (C drive)"
    } catch {
        Write-Log "wsl --install failed: $_" "ERROR"
        Write-Log "May need to enable WSL feature first:" "ERROR"
        Write-Log "  Run as admin: dism.exe /online /enable-feature /featurename:Microsoft-Windows-Subsystem-Linux /all /norestart" "ERROR"
        Write-Log "  Run as admin: dism.exe /online /enable-feature /featurename:VirtualMachinePlatform /all /norestart" "ERROR"
        Write-Log "  Then reboot and re-run this script" "ERROR"
        return
    }

    # 迁移 Ubuntu 到 D 盘
    Write-Log "Migrate Ubuntu to D drive..."
    $backupTar = "$InstallRoot\WSL\ubuntu-backup.tar"
    try {
        wsl --shutdown
        Start-Sleep -Seconds 3
        wsl --export Ubuntu $backupTar
        Write-Log "Ubuntu exported to $backupTar"
        wsl --unregister Ubuntu
        Write-Log "Ubuntu unregistered from C drive"
        wsl --import Ubuntu $wslDataDir $backupTar --version 2
        Write-Log "Ubuntu imported to D drive: $wslDataDir"
        Remove-Item $backupTar -Force -ErrorAction SilentlyContinue
        Write-Log "WSL2 Ubuntu migrated to D drive successfully"
    } catch {
        Write-Log "Migration failed (Ubuntu may still be on C drive): $_" "WARN"
        Write-Log "Manual migration commands:" "WARN"
        Write-Log "  wsl --shutdown" "WARN"
        Write-Log "  wsl --export Ubuntu D:\dev\WSL\ubuntu-backup.tar" "WARN"
        Write-Log "  wsl --unregister Ubuntu" "WARN"
        Write-Log "  wsl --import Ubuntu D:\dev\WSL\Ubuntu D:\dev\WSL\ubuntu-backup.tar --version 2" "WARN"
    }
}

# ============ 5. Configure Flutter China mirror ============
function Set-FlutterMirror {
    Write-Log "--- Configure Flutter China mirror ---"
    [Environment]::SetEnvironmentVariable("FLUTTER_STORAGE_BASE_URL", "https://storage.flutter-io.cn", "User")
    [Environment]::SetEnvironmentVariable("PUB_HOSTED_URL", "https://pub.flutter-io.cn", "User")
    Write-Log "Set FLUTTER_STORAGE_BASE_URL and PUB_HOSTED_URL"
}

# ============ 6. Verify install ============
function Verify-Install {
    Write-Log "--- Verify install ---"
    $machinePath = [Environment]::GetEnvironmentVariable("Path","Machine")
    $userPath = [Environment]::GetEnvironmentVariable("Path","User")
    $env:Path = "$machinePath;$userPath"

    Write-Log "Go version:"
    try { & go version 2>&1 | ForEach-Object { Write-Log $_ } }
    catch { Write-Log "Go not available: $_" "WARN" }

    Write-Log "Flutter version:"
    try { & flutter --version 2>&1 | Select-Object -First 3 | ForEach-Object { Write-Log $_ } }
    catch { Write-Log "Flutter not available: $_" "WARN" }

    Write-Log "Docker version:"
    try { & docker --version 2>&1 | ForEach-Object { Write-Log $_ } }
    catch { Write-Log "Docker not available: $_" "WARN" }

    Write-Log "WSL list:"
    try { & wsl --list --verbose 2>&1 | ForEach-Object { Write-Log $_ } }
    catch { Write-Log "WSL not available: $_" "WARN" }
}

# ============ Main ============
Install-Go
Install-Flutter
Install-Docker
Install-WSL2
Set-FlutterMirror
Verify-Install

Write-Log "=== toolchain install done ==="
Write-Log "Log file: $LogFile"
Write-Host ""
Write-Host "================================================" -ForegroundColor Green
Write-Host "Install done! Please do the following:" -ForegroundColor Green
Write-Host "1. Reboot computer (for Docker Desktop and WSL2)" -ForegroundColor Green
Write-Host "2. After reboot, open PowerShell and run:" -ForegroundColor Green
Write-Host "   flutter doctor" -ForegroundColor Yellow
Write-Host "   go version" -ForegroundColor Yellow
Write-Host "   docker run hello-world" -ForegroundColor Yellow
Write-Host "3. First launch WSL Ubuntu to set username/password:" -ForegroundColor Green
Write-Host "   wsl -d Ubuntu" -ForegroundColor Yellow
Write-Host "================================================" -ForegroundColor Green
