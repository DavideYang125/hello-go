@echo off
REM Windows API 测试脚本
REM 使用 PowerShell 的 Invoke-RestMethod

set BASE_URL=http://localhost:8080

echo ========================================
echo 并发任务管理服务 - API 测试脚本
echo ========================================
echo.

echo 1. 健康检查
echo.
curl -X GET %BASE_URL%/health
echo.
echo.

echo 2. 快速创建 10 个测试任务
echo.
curl -X POST %BASE_URL%/api/tasks/quick/10
echo.
echo.

echo 等待 3 秒...
timeout /t 3 /nobreak >nul

echo 3. 获取所有任务列表
echo.
curl -X GET %BASE_URL%/api/tasks
echo.
echo.

echo 4. 获取任务统计信息
echo.
curl -X GET %BASE_URL%/api/tasks/stats/summary
echo.
echo.

echo 5. 查看第一个任务详情
echo.
curl -X GET %BASE_URL%/api/tasks/1
echo.
echo.

echo 6. 创建单个任务
echo.
curl -X POST %BASE_URL%/api/tasks ^
  -H "Content-Type: application/json" ^
  -d "{\"name\":\"手动创建任务\",\"type\":\"normal\",\"priority\":5}"
echo.
echo.

echo 7. 批量创建任务
echo.
curl -X POST %BASE_URL%/api/tasks/batch ^
  -H "Content-Type: application/json" ^
  -d "[{\"name\":\"批量任务1\",\"type\":\"quick\",\"priority\":3},{\"name\":\"批量任务2\",\"type\":\"heavy\",\"priority\":8}]"
echo.
echo.

echo 8. 取消任务 2
echo.
curl -X DELETE %BASE_URL%/api/tasks/2
echo.
echo.

echo ========================================
echo 测试完成！
echo ========================================
echo.
echo 提示：你可以使用上面的命令组合进行测试
echo.
