<#
.SYNOPSIS
    Nạp dữ liệu seed vào PostgreSQL đang chạy trong docker compose (Windows).

.DESCRIPTION
    Mặc định chạy mọi file database\seeds\*.sql theo thứ tự tên.
    File SQL được copy vào container rồi chạy bằng psql -f để giữ nguyên
    encoding UTF-8 (tránh lỗi tiếng Việt khi pipe qua PowerShell 5.1).

.EXAMPLE
    .\deploy\scripts\seed.ps1

.EXAMPLE
    .\deploy\scripts\seed.ps1 -Files database\seeds\001_admin_user.sql
#>
[CmdletBinding()]
param(
    [string[]]$Files,
    [string]$Service = 'postgres'
)

$ErrorActionPreference = 'Stop'

function Write-Log([string]$Message) { Write-Host "[seed] $Message" }

function Invoke-Native {
    param([string]$Description, [scriptblock]$Command)
    & $Command
    if ($LASTEXITCODE -ne 0) { throw "[seed] LỖI: $Description (exit code $LASTEXITCODE)" }
}

$rootDir = (Resolve-Path (Join-Path $PSScriptRoot '..\..')).Path
Push-Location $rootDir
try {
    if (-not (Get-Command docker -ErrorAction SilentlyContinue)) {
        throw '[seed] LỖI: không tìm thấy lệnh docker'
    }

    $running = docker compose ps --status running -q $Service
    if (-not $running) {
        throw "[seed] LỖI: service '$Service' chưa chạy. Hãy chạy: docker compose up -d $Service"
    }

    if ($Files -and $Files.Count -gt 0) {
        $seedFiles = foreach ($f in $Files) {
            if (-not (Test-Path $f -PathType Leaf)) { throw "[seed] LỖI: không tìm thấy file: $f" }
            Get-Item $f
        }
    }
    else {
        $seedFiles = @(Get-ChildItem -Path 'database\seeds' -Filter '*.sql' -File | Sort-Object Name)
    }

    if (-not $seedFiles -or @($seedFiles).Count -eq 0) {
        throw '[seed] LỖI: không có file seed nào trong database\seeds\'
    }

    foreach ($file in $seedFiles) {
        Write-Log "Đang chạy $($file.Name) ..."
        $remote = "/tmp/seed_$($file.Name)"

        Invoke-Native "copy $($file.Name) vào container" { docker compose cp $file.FullName "${Service}:$remote" }
        try {
            # Biến POSTGRES_USER / POSTGRES_DB được đọc bên trong container
            $psql = 'psql -v ON_ERROR_STOP=1 -q -U $POSTGRES_USER -d $POSTGRES_DB -f ' + $remote
            Invoke-Native "chạy $($file.Name)" { docker compose exec -T $Service sh -c $psql }
        }
        finally {
            docker compose exec -T $Service rm -f $remote | Out-Null
        }
    }

    Write-Log "Hoàn tất ($(@($seedFiles).Count) file)."
}
finally {
    Pop-Location
}
