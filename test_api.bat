@echo off
REM Quick API test for Windows (using Python if available)

echo ========================================
echo CarSpider API Connectivity Test
echo ========================================
echo.

where python >nul 2>nul
if errorlevel 1 (
    echo Python not found. Trying to use curl...
    echo.
    curl -X POST "https://m.gasgoo.com/News2021/Index.aspx/GetNewsList" ^
      -H "Content-Type: application/json" ^
      -H "User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36" ^
      -d "{\"classid\":\"23\",\"isFirstPage\":1,\"lastArticleId\":0,\"lastIssueTime\":\"\"}"
    echo.
    echo If you see JSON data above with article titles, the API is working!
) else (
    echo Running Python API test...
    echo.
    python scripts\test_api.py
)

echo.
echo ========================================
pause
