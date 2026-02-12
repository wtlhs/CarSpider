@echo off
REM Initialization script for Windows

echo Initializing CarSpider...

REM Initialize Go module
go mod init github.com/wtlhs/CarSpider 2>nul
if errorlevel 1 (
    echo Module already initialized
)

REM Download dependencies
echo Downloading dependencies...
go get golang.org/x/net/html
go mod tidy

echo.
echo Initialization complete!
echo.
echo To build:
echo   make build
echo   OR
echo   go build -o bin/carspider.exe ./cmd/carspider
echo.
echo To run:
echo   carspider.exe
pause
