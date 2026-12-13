@echo off
setlocal
pushd "%~dp0.."
set "SWAG_DIR="
for /f "delims=" %%P in ('go env GOBIN') do set "SWAG_DIR=%%P"
if not defined SWAG_DIR for /f "delims=" %%P in ('go env GOPATH') do set "SWAG_DIR=%%P\bin"
if not exist "%SWAG_DIR%\swag.exe" (
    echo Install the generator: go install github.com/swaggo/swag/cmd/swag@v1.16.6
    goto failed
)
go version -m "%SWAG_DIR%\swag.exe" | findstr /C:"github.com/swaggo/swag	v1.16.6" >nul
if errorlevel 1 (
    echo Required generator module version: github.com/swaggo/swag v1.16.6
    goto failed
)
"%SWAG_DIR%\swag.exe" init -g main.go -d ./cmd/api,./internal/http,./internal/core --parseInternal --generatedTime=false -o ./docs --outputTypes go,json,yaml
if errorlevel 1 goto failed
if not exist "api" mkdir "api"
copy /Y "docs\swagger.yaml" "api\openapi.yaml" >nul
if errorlevel 1 goto failed
echo Documentation generated: docs and api/openapi.yaml
popd
exit /b 0
:failed
popd
exit /b 1
