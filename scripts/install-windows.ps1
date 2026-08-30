[CmdletBinding()]
param(
    [string]$InstallDir = (Join-Path $env:LOCALAPPDATA "Programs\terminal-bloger-helper"),
    [switch]$NoPath,
    [switch]$InstallDependencies
)

$ErrorActionPreference = "Stop"
Set-StrictMode -Version Latest

$AppName = "terminal-bloger-helper"
$ProjectDir = Split-Path -Parent $PSScriptRoot
$ConfigDir = Join-Path $env:APPDATA $AppName
$ManifestPath = Join-Path $ConfigDir "install-manifest.txt"
$BinaryPath = Join-Path $InstallDir "$AppName.exe"
$UninstallPath = Join-Path $InstallDir "uninstall.ps1"
$TempDir = Join-Path ([IO.Path]::GetTempPath()) ("{0}-build-{1}" -f $AppName, [Guid]::NewGuid().ToString("N"))

if (-not (Test-Path -LiteralPath (Join-Path $ProjectDir "go.mod") -PathType Leaf)) {
    throw "go.mod не найден в $ProjectDir"
}
if (-not (Get-Command go -ErrorAction SilentlyContinue)) {
    throw "Go не установлен или отсутствует в PATH. Установите Go с https://go.dev/dl/"
}

New-Item -ItemType Directory -Path $TempDir -Force | Out-Null
try {
    $Version = "dev"
    $Commit = "none"
    if (Get-Command git -ErrorAction SilentlyContinue) {
        & git -C $ProjectDir rev-parse --is-inside-work-tree *> $null
        if ($LASTEXITCODE -eq 0) {
            $VersionValue = & git -C $ProjectDir describe --tags --always --dirty 2>$null
            if ($LASTEXITCODE -eq 0 -and $VersionValue) { $Version = $VersionValue.Trim() }
            $CommitValue = & git -C $ProjectDir rev-parse --short HEAD 2>$null
            if ($LASTEXITCODE -eq 0 -and $CommitValue) { $Commit = $CommitValue.Trim() }
        }
    }
    $BuildDate = [DateTime]::UtcNow.ToString("yyyy-MM-ddTHH:mm:ssZ")
    $Module = "github.com/C4be/terminal_bloger_helper"
    $LdFlags = "-X $Module/internal/buildinfo.Version=$Version -X $Module/internal/buildinfo.Commit=$Commit -X $Module/internal/buildinfo.Date=$BuildDate"
    $BuiltBinary = Join-Path $TempDir "$AppName.exe"

    Write-Host "Собираю $AppName…"
    Push-Location $ProjectDir
    try {
        & go build -trimpath -ldflags $LdFlags -o $BuiltBinary .
        if ($LASTEXITCODE -ne 0) { throw "go build завершился с кодом $LASTEXITCODE" }
    }
    finally {
        Pop-Location
    }

    New-Item -ItemType Directory -Path $InstallDir -Force | Out-Null
    New-Item -ItemType Directory -Path $ConfigDir -Force | Out-Null
    Copy-Item -LiteralPath $BuiltBinary -Destination $BinaryPath -Force
    Copy-Item -LiteralPath (Join-Path $PSScriptRoot "uninstall-windows.ps1") -Destination $UninstallPath -Force
    Set-Content -LiteralPath $ManifestPath -Value @($BinaryPath, $UninstallPath) -Encoding UTF8

    if (-not $NoPath) {
        $UserPath = [Environment]::GetEnvironmentVariable("Path", "User")
        $Entries = @($UserPath -split ";" | Where-Object { $_ })
        if (-not ($Entries | Where-Object { $_.TrimEnd('\') -ieq $InstallDir.TrimEnd('\') })) {
            $NewPath = (@($Entries) + $InstallDir) -join ";"
            [Environment]::SetEnvironmentVariable("Path", $NewPath, "User")
            $env:Path = "$InstallDir;$env:Path"
            Write-Host "Каталог добавлен в пользовательский PATH: $InstallDir"
        }
    }

    Write-Host "Установлено: $BinaryPath"
    Write-Host "Деинсталлятор: $UninstallPath"
    & $BinaryPath doctor
    if ($InstallDependencies) {
        & $BinaryPath doctor --install
        if ($LASTEXITCODE -ne 0) { throw "Установка зависимостей не завершена" }
    }

    Write-Host ""
    Write-Host "Готово. Откройте новый PowerShell и выполните:"
    Write-Host "  terminal-bloger-helper --help"
    Write-Host "  terminal-bloger-helper config init"
    Write-Host "  terminal-bloger-helper video --help"
}
finally {
    if (Test-Path -LiteralPath $TempDir) {
        Remove-Item -LiteralPath $TempDir -Recurse -Force
    }
}
