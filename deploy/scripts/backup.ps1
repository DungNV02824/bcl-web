<#
.SYNOPSIS
    Sao lưu database bằng pg_dump (định dạng custom, đã nén) — bản cho Windows.

.DESCRIPTION
    pg_dump chạy bên trong container, ghi ra /tmp rồi được copy về
    database\backups\<db>_yyyyMMdd_HHmmss.dump. Không dùng pipe stdout vì
    PowerShell 5.1 làm hỏng dữ liệu nhị phân khi chuyển qua pipeline.

.PARAMETER KeepDays
    Nếu > 0: xoá các file .dump cũ hơn số ngày này.

.EXAMPLE
    .\deploy\scripts\backup.ps1

.EXAMPLE
    .\deploy\scripts\backup.ps1 -KeepDays 14
#>
[CmdletBinding()]
param(
    [int]$KeepDays = 0,
    [string]$Service = 'postgres',
    [string]$BackupDir = 'database\backups'
)

$ErrorActionPreference = 'Stop'

function Write-Log([string]$Message) { Write-Host "[backup] $Message" }

function Invoke-Native {
    param([string]$Description, [scriptblock]$Command)
    & $Command
    if ($LASTEXITCODE -ne 0) { throw "[backup] LỖI: $Description (exit code $LASTEXITCODE)" }
}

$rootDir = (Resolve-Path (Join-Path $PSScriptRoot '..\..')).Path
Push-Location $rootDir
try {
    if (-not (Get-Command docker -ErrorAction SilentlyContinue)) {
        throw '[backup] LỖI: không tìm thấy lệnh docker'
    }

    $running = docker compose ps --status running -q $Service
    if (-not $running) {
        throw "[backup] LỖI: service '$Service' chưa chạy. Hãy chạy: docker compose up -d $Service"
    }

    New-Item -ItemType Directory -Force -Path $BackupDir | Out-Null

    $dbName = (docker compose exec -T $Service sh -c 'printf %s $POSTGRES_DB' | Out-String).Trim()
    if (-not $dbName) { throw '[backup] LỖI: không đọc được tên database' }

    $timestamp = Get-Date -Format 'yyyyMMdd_HHmmss'
    $fileName = "${dbName}_${timestamp}.dump"
    $remote = "/tmp/$fileName"
    $local = Join-Path (Resolve-Path $BackupDir).Path $fileName

    Write-Log "Đang sao lưu database '$dbName' ..."
    try {
        $dump = 'pg_dump -U $POSTGRES_USER -d $POSTGRES_DB --format=custom --no-owner --no-acl -f ' + $remote
        Invoke-Native 'pg_dump' { docker compose exec -T $Service sh -c $dump }
        Invoke-Native 'copy file backup về máy' { docker compose cp "${Service}:$remote" $local }
    }
    finally {
        docker compose exec -T $Service rm -f $remote | Out-Null
    }

    $item = Get-Item $local
    if ($item.Length -eq 0) { throw '[backup] LỖI: file backup rỗng' }
    Write-Log ("Đã tạo {0} ({1:N1} KB)" -f $item.FullName, ($item.Length / 1KB))

    if ($KeepDays -gt 0) {
        Write-Log "Xoá các bản backup cũ hơn $KeepDays ngày ..."
        $cutoff = (Get-Date).AddDays(-$KeepDays)
        Get-ChildItem -Path $BackupDir -Filter '*.dump' -File |
            Where-Object { $_.LastWriteTime -lt $cutoff } |
            ForEach-Object { Write-Log "  xoá $($_.Name)"; Remove-Item $_.FullName -Force -Confirm:$false }
    }
}
finally {
    Pop-Location
}
