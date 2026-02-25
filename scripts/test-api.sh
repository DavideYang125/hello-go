#!/bin/bash
# Linux/macOS API 测试脚本

BASE_URL="http://localhost:8080"

echo "========================================"
echo "并发任务管理服务 - API 测试脚本"
echo "========================================"
echo ""

echo "1. 健康检查"
echo ""
curl -X GET ${BASE_URL}/health
echo -e "\n"

echo "2. 快速创建 10 个测试任务"
echo ""
curl -X POST ${BASE_URL}/api/tasks/quick/10
echo -e "\n"

echo "等待 3 秒..."
sleep 3

echo "3. 获取所有任务列表"
echo ""
curl -X GET ${BASE_URL}/api/tasks
echo -e "\n"

echo "4. 获取任务统计信息"
echo ""
curl -X GET ${BASE_URL}/api/tasks/stats/summary
echo -e "\n"

echo "5. 查看第一个任务详情"
echo ""
curl -X GET ${BASE_URL}/api/tasks/1
echo -e "\n"

echo "6. 创建单个任务"
echo ""
curl -X POST ${BASE_URL}/api/tasks \
  -H "Content-Type: application/json" \
  -d '{"name":"手动创建任务","type":"normal","priority":5}'
echo -e "\n"

echo "7. 批量创建任务"
echo ""
curl -X POST ${BASE_URL}/api/tasks/batch \
  -H "Content-Type: application/json" \
  -d '[{"name":"批量任务1","type":"quick","priority":3},{"name":"批量任务2","type":"heavy","priority":8}]'
echo -e "\n"

echo "8. 取消任务 2"
echo ""
curl -X DELETE ${BASE_URL}/api/tasks/2
echo -e "\n"

echo "========================================"
echo "测试完成！"
echo "========================================"
