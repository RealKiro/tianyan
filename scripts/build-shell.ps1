# 一键准备 Qt 6 构建环境并编译原生外壳（Windows）。
#
# 用法：
#   powershell -ExecutionPolicy Bypass -File scripts/build-shell.ps1
#   powershell -ExecutionPolicy Bypass -File scripts/build-shell.ps1 -QtDir C:\Qt\6.8.3\mingw_64
#
# 说明：脚本用 aqtinstall 拉取 Qt 与 MinGW（约 1 GB），只在本机安装，不改系统环境变量。

param(
    [string]$QtVersion = "6.8.3",
    [string]$QtDir = "",
    [string]$BuildDir = "desktop/build",
    [switch]$ConfigureOnly
)

$ErrorActionPreference = "Stop"
$root = Split-Path -Parent (Split-Path -Parent $MyInvocation.MyCommand.Path)
Set-Location $root

function Have($name) { return [bool](Get-Command $name -ErrorAction SilentlyContinue) }

if (-not $QtDir) {
    if (-not (Have "python")) { throw "未找到 python，请先安装 Python 3.10+（https://www.python.org/downloads/）" }

    Write-Host "== 安装构建工具 (cmake / ninja / aqtinstall) =="
    python -m pip install --upgrade pip | Out-Null
    python -m pip install cmake ninja aqtinstall | Out-Null

    $qtRoot = "C:\Qt"
    if (-not (Test-Path (Join-Path $qtRoot $QtVersion))) {
        Write-Host "== 下载 Qt $QtVersion (win64_mingw) =="
        python -m aqt install-qt windows desktop $QtVersion win64_mingw -O $qtRoot
        if ($LASTEXITCODE -ne 0) { throw "Qt 下载失败，请改用官方 Online Installer 后通过 -QtDir 指定路径" }
    }
    $QtDir = Join-Path $qtRoot "$QtVersion\mingw_64"
    if (-not (Test-Path $QtDir)) {
        $candidate = Get-ChildItem (Join-Path $qtRoot $QtVersion) -Directory |
            Where-Object { $_.Name -like "mingw*" } | Select-Object -First 1
        if ($candidate) { $QtDir = $candidate.FullName }
    }
    if (-not (Test-Path $QtDir)) { throw "未找到 Qt 安装目录，请用 -QtDir 手动指定（包含 lib/cmake/Qt6 的目录）" }
}

Write-Host "== Qt: $QtDir =="
$env:PATH = "$QtDir\bin;" + $env:PATH

$gen = "Ninja"
if (-not (Have "ninja")) { $gen = "MinGW Makefiles" }

$args = @("-S", "desktop", "-B", $BuildDir, "-DCMAKE_BUILD_TYPE=Release", "-DCMAKE_PREFIX_PATH=$QtDir")
if ($gen) { $args += @("-G", $gen) }

Write-Host "== 配置 ($gen) =="
& cmake @args
if ($LASTEXITCODE -ne 0) { throw "CMake 配置失败" }

if (-not $ConfigureOnly) {
    Write-Host "== 编译 =="
    cmake --build $BuildDir --config Release
    if ($LASTEXITCODE -ne 0) { throw "编译失败" }
    $exe = Join-Path $BuildDir "tianyan-shell.exe"
    if (Test-Path $exe) {
        Write-Host ""
        Write-Host "完成：$exe" -ForegroundColor Green
        Write-Host "把它复制到 teacher.exe 同目录，内核会自动拉起原生外壳。"
    }
}

<#
部署提示（免安装运行）：
  windeployqt --release --no-translations desktop\build\tianyan-shell.exe
会把 Qt 运行库复制到产物目录，便于随教师端一起打包。
#>
