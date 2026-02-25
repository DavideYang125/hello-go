package handler

import (
	"net/http"
	"hello-go/internal/model"
	"hello-go/internal/service"
	"strconv"

	"github.com/gin-gonic/gin"
)

// TaskHandler 任务 HTTP 处理器
// 类似 .NET 的 Controller
type TaskHandler struct {
	service *service.TaskService
}

// NewTaskHandler 创建任务处理器
func NewTaskHandler(service *service.TaskService) *TaskHandler {
	return &TaskHandler{
		service: service,
	}
}

// CreateTask 创建任务
// @Summary      创建任务
// @Description  创建一个新的并发任务，支持 quick、normal、heavy 三种类型
// @Tags         任务管理
// @Accept       json
// @Produce      json
// @Param        request body model.CreateTaskRequest true "任务创建请求"
// @Success      201  {object} map[string]interface{}  "任务创建成功"
// @Failure      400  {object} map[string]interface{}  "请求参数错误"
// @Failure      500  {object} map[string]interface{}  "服务器内部错误"
// @Router       /tasks [post]
func (h *TaskHandler) CreateTask(c *gin.Context) {
	var req model.CreateTaskRequest

	// 绑定和验证请求体
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"code":    400,
			"message": "Invalid request: " + err.Error(),
		})
		return
	}

	// 调用服务层创建任务
	task, err := h.service.CreateTask(&req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"code":    500,
			"message": err.Error(),
		})
		return
	}

	c.JSON(http.StatusCreated, gin.H{
		"code":    201,
		"message": "Task created successfully",
		"data":    task,
	})
}

// CreateBatchTasks 批量创建任务
// @Summary      批量创建任务
// @Description  一次性创建多个任务，最多支持 100 个
// @Tags         任务管理
// @Accept       json
// @Produce      json
// @Param        requests body []model.CreateTaskRequest true "任务创建请求列表"
// @Success      201  {object} map[string]interface{}  "批量任务创建成功"
// @Failure      400  {object} map[string]interface{}  "请求参数错误"
// @Router       /tasks/batch [post]
func (h *TaskHandler) CreateBatchTasks(c *gin.Context) {
	var requests []model.CreateTaskRequest

	if err := c.ShouldBindJSON(&requests); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"code":    400,
			"message": "Invalid request: " + err.Error(),
		})
		return
	}

	if len(requests) == 0 {
		c.JSON(http.StatusBadRequest, gin.H{
			"code":    400,
			"message": "Task list cannot be empty",
		})
		return
	}

	// 转换为指针切片
	reqPtrs := make([]*model.CreateTaskRequest, len(requests))
	for i := range requests {
		reqPtrs[i] = &requests[i]
	}

	tasks, errs := h.service.CreateBatchTasks(reqPtrs)

	c.JSON(http.StatusCreated, gin.H{
		"code":    201,
		"message": "Batch tasks created",
		"data": gin.H{
			"created": len(tasks),
			"failed":  len(errs),
			"errors":  errs,
		},
	})
}

// GetTask 获取任务详情
// @Summary      获取任务详情
// @Description  根据任务 ID 获取任务的详细信息，包括进度、状态、结果等
// @Tags         任务管理
// @Accept       json
// @Produce      json
// @Param        id   path      int  true  "任务 ID"
// @Success      200  {object} map[string]interface{}  "获取成功"
// @Failure      400  {object} map[string]interface{}  "请求参数错误"
// @Failure      404  {object} map[string]interface{}  "任务不存在"
// @Router       /tasks/{id} [get]
func (h *TaskHandler) GetTask(c *gin.Context) {
	id, err := parseTaskID(c)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"code":    400,
			"message": err.Error(),
		})
		return
	}

	task, err := h.service.GetTask(id)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{
			"code":    404,
			"message": err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"code":    200,
		"message": "Success",
		"data":    task,
	})
}

// GetAllTasks 获取所有任务
// @Summary      获取所有任务
// @Description  获取所有任务的简要信息列表
// @Tags         任务管理
// @Accept       json
// @Produce      json
// @Success      200  {object} map[string]interface{}  "获取成功"
// @Router       /tasks [get]
func (h *TaskHandler) GetAllTasks(c *gin.Context) {
	tasks := h.service.GetAllTasks()

	c.JSON(http.StatusOK, gin.H{
		"code":    200,
		"message": "Success",
		"data": gin.H{
			"total": len(tasks),
			"tasks": tasks,
		},
	})
}

// CancelTask 取消任务
// @Summary      取消任务
// @Description  取消指定 ID 的任务（仅可取消 pending 或 running 状态的任务）
// @Tags         任务管理
// @Accept       json
// @Produce      json
// @Param        id   path      int  true  "任务 ID"
// @Success      200  {object} map[string]interface{}  "取消成功"
// @Failure      400  {object} map[string]interface{}  "请求参数错误"
// @Failure      404  {object} map[string]interface{}  "任务不存在"
// @Router       /tasks/{id} [delete]
func (h *TaskHandler) CancelTask(c *gin.Context) {
	id, err := parseTaskID(c)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"code":    400,
			"message": err.Error(),
		})
		return
	}

	if err := h.service.CancelTask(id); err != nil {
		c.JSON(http.StatusNotFound, gin.H{
			"code":    404,
			"message": err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"code":    200,
		"message": "Task cancelled successfully",
	})
}

// GetStats 获取任务统计
// @Summary      获取任务统计
// @Description  获取任务的总数、各状态的任务数量等统计信息
// @Tags         任务管理
// @Accept       json
// @Produce      json
// @Success      200  {object} map[string]interface{}  "获取成功"
// @Router       /tasks/stats/summary [get]
func (h *TaskHandler) GetStats(c *gin.Context) {
	stats := h.service.GetStats()

	c.JSON(http.StatusOK, gin.H{
		"code":    200,
		"message": "Success",
		"data":    stats,
	})
}

// parseTaskID 从 URL 参数中解析任务 ID
func parseTaskID(c *gin.Context) (int, error) {
	var id struct {
		ID int `uri:"id" binding:"required,min=1"`
	}

	if err := c.ShouldBindUri(&id); err != nil {
		return 0, err
	}

	return id.ID, nil
}

// CreateQuickTasks 快速创建测试任务
// @Summary      快速创建测试任务
// @Description  快速创建指定数量的随机测试任务，最多支持 100 个
// @Tags         任务管理
// @Accept       json
// @Produce      json
// @Param        count   path      int  true  "任务数量 (1-100)"
// @Success      201  {object} map[string]interface{}  "创建成功"
// @Failure      400  {object} map[string]interface{}  "请求参数错误"
// @Router       /tasks/quick/{count} [post]
func (h *TaskHandler) CreateQuickTasks(c *gin.Context) {
	countStr := c.Param("count")
	count, err := strconv.Atoi(countStr)
	if err != nil || count <= 0 || count > 100 {
		c.JSON(http.StatusBadRequest, gin.H{
			"code":    400,
			"message": "Count must be between 1 and 100",
		})
		return
	}

	taskTypes := []string{"quick", "normal", "heavy"}
	requests := make([]model.CreateTaskRequest, count)

	for i := 0; i < count; i++ {
		requests[i] = model.CreateTaskRequest{
			Name:     "Auto Task " + strconv.Itoa(i+1),
			Type:     taskTypes[i%3],
			Priority: (i%10)+1,
		}
	}

	reqPtrs := make([]*model.CreateTaskRequest, len(requests))
	for i := range requests {
		reqPtrs[i] = &requests[i]
	}

	tasks, _ := h.service.CreateBatchTasks(reqPtrs)

	c.JSON(http.StatusCreated, gin.H{
		"code":    201,
		"message": "Quick tasks created",
		"data": gin.H{
			"created": len(tasks),
			"tasks":   tasks,
		},
	})
}
