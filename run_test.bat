@echo off
setlocal enabledelayedexpansion

echo ========================================
echo CarSpider Test - Class 23 (2 Pages)
echo ========================================
echo.

REM Try to find Go in common locations
set GO_FOUND=0

REM Check if go is in PATH
where go >nul 2>nul
if not errorlevel 1 (
    set GO_FOUND=1
    set GO_CMD=go
)

REM If not in PATH, try common installation paths
if !GO_FOUND! equ 0 (
    if exist "C:\Program Files\Go\bin\go.exe" (
        set GO_FOUND=1
        set "GO_CMD=C:\Program Files\Go\bin\go.exe"
    )
)

if !GO_FOUND! equ 0 (
    if exist "%LOCALAPPDATA%\Programs\go\bin\go.exe" (
        set GO_FOUND=1
        set "!GO_CMD=!LOCALAPPDATA!\Programs\go\bin\go.exe"
    )
)

if !GO_FOUND! equ 0 (
    echo ERROR: Go not found!
    echo.
    echo Please install Go from https://golang.org/dl/
    echo Or add Go to your system PATH
    echo.
    echo Common Go installation locations:
    echo   - C:\Program Files\Go\bin\go.exe
    echo   - %%LOCALAPPDATA%%\Programs\go\bin\go.exe
    pause
    exit /b 1
)

echo Found Go: !GO_CMD!
echo.
echo Checking Go version...
"!GO_CMD!" version
echo.

REM Change to script directory
cd /d "%~dp0"

echo ========================================
echo Step 1: Initializing dependencies
echo ========================================
echo.

"!GO_CMD!" mod download
"!GO_CMD!" get golang.org/x/net/html
"!GO_CMD!" mod tidy

echo.
echo ========================================
echo Step 2: Building test version
echo ========================================
echo.

"!GO_CMD!" build -o bin\test.exe .\cmd\test
if errorlevel 1 (
    echo.
    echo Build FAILED! Please check the errors above.
    pause
    exit /b 1
)

echo Build SUCCESS!
echo.
echo ========================================
echo Step 3: Running test
echo ========================================
echo.

bin\test.exe

echo.
echo ========================================
echo Test complete!
echo ========================================
echo.
echo Check the 'test_output' directory for results
echo.
pause
