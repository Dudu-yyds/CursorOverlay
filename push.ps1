# -*- coding: utf-8 -*-
# ============================================================
#  一键推送到 GitHub
#
#  用法（在本文件所在目录打开 PowerShell 后执行）：
#    .\push.ps1 -Repo https://github.com/<你的用户名>/CursorOverlay.git
#
#  首次推送时 Windows 会弹出 GitHub 登录窗口（Git Credential Manager），
#  点授权即可；凭据会被保存，以后推送不再询问。
# ============================================================

param(
    [Parameter(Mandatory = $true)]
    [string]$Repo,

    [string]$Branch = "main"
)

$ErrorActionPreference = "Stop"
$here = Split-Path -Parent $MyInvocation.MyCommand.Path
Set-Location $here

if (-not (Test-Path ".git")) {
    Write-Host "[ERROR] 当前目录不是 git 仓库：$here" -ForegroundColor Red
    exit 1
}

# 已有 origin 就更新，没有就添加
$existing = (git remote 2>$null) -split "`n" | Where-Object { $_.Trim() -eq "origin" }
if ($existing) {
    git remote set-url origin $Repo
    Write-Host "[INFO] 已更新 origin -> $Repo"
} else {
    git remote add origin $Repo
    Write-Host "[INFO] 已添加 origin -> $Repo"
}

# 统一分支名
$current = (git rev-parse --abbrev-ref HEAD).Trim()
if ($current -ne $Branch) {
    git branch -M $Branch
    Write-Host "[INFO] 分支已重命名为 $Branch"
}

Write-Host "[INFO] 正在推送 ... 如果弹出 GitHub 登录窗口，请授权" -ForegroundColor Cyan
git push -u origin $Branch
if ($LASTEXITCODE -ne 0) {
    Write-Host ""
    Write-Host "[FAIL] 推送未成功。常见原因：" -ForegroundColor Red
    Write-Host "  1. 仓库还没在 GitHub 上创建：先到 https://github.com/new 建一个空仓库，不要勾选 README"
    Write-Host "  2. 没有推送权限：确认仓库地址里的用户名/仓库名正确，或改用 Personal Access Token"
    Write-Host "  3. 网络问题：可给 git 配代理，git config --global http.proxy http://127.0.0.1:PORT"
    exit 1
}

Write-Host ""
Write-Host "[OK] 已推送。仓库地址：$Repo" -ForegroundColor Green