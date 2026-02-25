@echo off
REM Windows 构建脚本
REM 类似 .NET 的 dotnet build

echo Building Go project...

REM 创建输出目录
if not exist bin mkdir bin

REM 编译项目
go build -o bin/server.exe cmd/server/main.go

if %ERRORLEVEL% EQU 0 (
    echo Build successful!
    echo Output: bin\server.exe
) else (
    echo Build failed!
    exit /b 1
)
