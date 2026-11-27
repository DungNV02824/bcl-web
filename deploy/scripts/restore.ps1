<#
.SYNOPSIS
    Khôi phục database từ file backup (.dump hoặc .sql) — bản cho Windows.

.DESCRIPTION
    File được copy vào container rồi chạy pg_restore (.dump) hoặc psql -f (.sql).
    CẢNH BÁO: các đối tượng có trong bản backup sẽ bị ghi đè
    (pg_restore --clean --if-exists). Nên dừng backend trước:
        docker compose stop backend

.EXAMPLE
    .\deploy\scripts\restore.ps1 database\backups\bcl_web_20250101_020000.dump

.EXAMPLE
    .\deploy\scripts\restore.ps1 -File backup.sql -Yes
#>
[CmdletBinding()]
param(
    [Parameter(Mandatory = $true, Position = 0)]
    [string]$File,
    [switch]$Yes,
    [string]$Service = 'postgres'
)

$ErrorActionPreference = 'Stop'

function Write-Log([string]$Message) { Write-Host "[restore] $Message" }

function Invoke-Native {
    param([string]$Description, [scriptblock]$Command)
    & $Command
    if ($LASTEXITCODE -ne 0) { throw "[restore] LỖI: $Description (exit code $LASTEXITCODE)" }
}

if (-not (Test-Path $File -PathType Leaf)) { throw "[restore] LỖI: không tìm thấy file: $File" }
$item = Get-Item $File
$ext = $item.Extension.ToLowerInvariant()
if ($ext -notin @('.dump', '.sql')) { throw '[restore] LỖI: định dạng không hỗ trợ (chỉ .dump, .sql)' }

$rootDir = (Resolve-Path (Join-Path $PSScriptRoot '..\..')).Path
Push-Location $rootDir
try {
    if (-not (Get-Command docker -ErrorAction SilentlyContinue)) {
        throw '[restore] LỖI: không tìm thấy lệnh docker'
    }

    $running = docker compose ps --status running -q $Service
    if (-not $running) {
        throw "[restore] LỖI: service '$Service' chưa chạy. Hãy chạy: docker compose up -d $Service"
    }

    $dbName = (docker compose exec -T $Service sh -c 'printf %s $POSTGRES_DB' | Out-String).Trim()

    if (-not $Yes) {
        $answer = Read-Host "Khôi phục '$($item.Name)' vào database '$dbName'? Dữ liệu hiện tại sẽ bị ghi đè. [y/N]"
        if ($answer -notmatch '^(y|yes)$') { Write-Log 'Đã huỷ.'; return }
    }

    $remote = "/tmp/restore$ext"

    Write-Log "Đang khôi phục $($item.Name) -> $dbName ..."
    try {
        Invoke-Native 'copy file vào container' { docker compose cp $item.FullName "${Service}:$remote" }

        if ($ext -eq '.dump') {
            $cmd = 'pg_restore -U $POSTGRES_USER -d $POSTGRES_DB --clean --if-exists --no-owner --no-acl --single-transaction ' + $remote
        }
        else {
            $cmd = 'psql -v ON_ERROR_STOP=1 -q -U $POSTGRES_USER -d $POSTGRES_DB -f ' + $remote
        }
        Invoke-Native 'khôi phục dữ liệu' { docker compose exec -T $Service sh -c $cmd }
    }
    finally {
        docker compose exec -T $Service rm -f $remote | Out-Null
    }

    Write-Log 'Hoàn tất. Khởi động lại backend nếu đã dừng: docker compose start backend'
}
finally {
    Pop-Location
}
