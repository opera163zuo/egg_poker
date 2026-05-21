@echo off
chcp 65001 >nul
if "%~1"=="" (
    for /f %%i in ('powershell -NoProfile -Command "Get-Date -Format yyyy.MM.dd"') do set VERSION=v%%i.1-beta
) else (
    set VERSION=%~1
)
echo ========================================
echo  egg_poker - 构建工具
echo  版本: %VERSION%
echo ========================================

if not exist release mkdir release

echo.
echo [1/3] 编译 Windows 64位版...
go build -ldflags="-s -w -X main.Version=%VERSION%" -o egg_poker.exe .
if errorlevel 1 goto :fail

echo [2/3] 复制到 release 目录...
copy /Y egg_poker.exe release\egg_poker_%VERSION%_win64.exe >nul
if errorlevel 1 goto :fail

echo [3/3] 生成 Windows zip 包...
powershell -NoProfile -Command "Compress-Archive -LiteralPath 'release\egg_poker_%VERSION%_win64.exe' -DestinationPath 'release\egg_poker_%VERSION%_win64.zip' -Force"
if errorlevel 1 goto :fail

echo.
echo ========================================
echo  完成
echo  Windows: egg_poker.exe
echo  Release: release\egg_poker_%VERSION%_win64.exe
echo  Zip: release\egg_poker_%VERSION%_win64.zip
echo  运行: egg_poker.exe
echo ========================================
pause
goto :eof

:fail
echo.
echo 构建失败，请检查上面的错误输出。
pause
exit /b 1
