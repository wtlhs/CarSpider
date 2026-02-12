@echo off
REM Test script for Windows

echo ========================================
echo CarSpider Test - 2 Pages of Class 23
echo ========================================
echo.

REM Check if Go is installed
where go >nul 2>nul
if errorlevel 1 (
    echo ERROR: Go is not installed or not in PATH
    echo Please install Go from https://golang.org/dl/
    pause
    exit /b 1
)

echo Go version:
go version
echo.

REM Initialize dependencies
echo Step 1: Downloading dependencies...
go mod download
go get golang.org/x/net/html
go mod tidy
echo.

REM Build test version
echo Step 2: Building test version...
go build -o bin/test.exe ./cmd/test
if errorlevel 1 (
    echo Build failed!
    pause
    exit /b 1
)
echo Build successful!
echo.

REM Run test
echo Step 3: Running test...
echo.
bin\test.exe
echo.

echo ========================================
echo Test complete!
echo Check the 'test_output' directory for results
echo ========================================
pause
