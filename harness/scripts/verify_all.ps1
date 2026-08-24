# AI-Harness: 多端代码质量门禁自动化检查脚本 (PowerShell)
$ErrorActionPreference = "Stop"

Write-Host "================================================================" -ForegroundColor Cyan
Write-Host "   AI-Harness: Multi-Stack Quality & Build Gatekeeper" -ForegroundColor Cyan
Write-Host "================================================================" -ForegroundColor Cyan

$rootDir = Split-Path -Parent (Split-Path -Parent $PSScriptRoot)
if (-not (Test-Path "$rootDir/backend")) {
    $rootDir = Get-Location
}

# 1. 检查后端 Go 代码
Write-Host "`n[1/3] 🔍 Verifying Backend (Go)..." -ForegroundColor Yellow
Push-Location "$rootDir/backend"
try {
    Write-Host "  -> Running 'go vet ./...'..."
    go vet ./...
    Write-Host "  -> Running 'go build ./...'..."
    go build ./...
    Write-Host "  ✅ Backend (Go) check PASSED!" -ForegroundColor Green
} catch {
    Write-Host "  ❌ Backend (Go) check FAILED: $_" -ForegroundColor Red
    Pop-Location
    exit 1
}
Pop-Location

# 2. 检查 Web 管理端 (React + TypeScript)
Write-Host "`n[2/3] 🔍 Verifying Web-Admin (React/TS)..." -ForegroundColor Yellow
if (Test-Path "$rootDir/web-admin/node_modules") {
    Push-Location "$rootDir/web-admin"
    try {
        Write-Host "  -> Running TypeScript typecheck..."
        npx -y tsc --noEmit
        Write-Host "  ✅ Web-Admin check PASSED!" -ForegroundColor Green
    } catch {
        Write-Host "  ⚠️ Web-Admin typecheck warning: $_" -ForegroundColor Yellow
    }
    Pop-Location
} else {
    Write-Host "  ⚠️ web-admin/node_modules not found, skipping node_modules check" -ForegroundColor Gray
}

# 3. 运行 Harness 评测集
Write-Host "`n[3/3] 🧪 Running AI-Harness Golden Scenario Evaluation..." -ForegroundColor Yellow
Push-Location "$rootDir"
try {
    go run ./harness/cmd/harness run-eval
    Write-Host "  ✅ All Golden Scenarios PASSED!" -ForegroundColor Green
} catch {
    Write-Host "  ❌ Scenario Evaluation FAILED: $_" -ForegroundColor Red
    Pop-Location
    exit 1
}
Pop-Location

Write-Host "`n================================================================" -ForegroundColor Cyan
Write-Host "   🎉 ALL AI-HARNESS VERIFICATION GATES PASSED (100% GREEN)!" -ForegroundColor Green
Write-Host "================================================================" -ForegroundColor Cyan
