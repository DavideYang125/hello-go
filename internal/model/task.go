package model

import "time"

// TaskStatus 任务状态
// 类似 .NET 的 Enum
type TaskStatus string

const (
	TaskStatusPending   TaskStatus = "pending"   // 待执行
	TaskStatusRunning   TaskStatus = "running"   // 执行中
	TaskStatusCompleted TaskStatus = "completed" // 已完成
	TaskStatusFailed    TaskStatus = "failed"    // 失败
	TaskStatusCancelled TaskStatus = "cancelled" // 已取消
)

// Task 任务模型
type Task struct {
	ID          int         `json:"id"`                     // 任务 ID
	Name        string      `json:"name"`                   // 任务名称
	Type        string      `json:"type"`                   // 任务类型
	Status      TaskStatus  `json:"status"`                 // 任务状态
	Priority    int         `json:"priority"`               // 优先级 (1-10)
	Progress    float64     `json:"progress"`               // 进度 (0-100)
	Result      interface{} `json:"result,omitempty"`       // 执行结果
	Error       string      `json:"error,omitempty"`        // 错误信息
	CreatedAt   time.Time   `json:"created_at"`             // 创建时间
	StartedAt   *time.Time  `json:"started_at,omitempty"`   // 开始时间
	CompletedAt *time.Time  `json:"completed_at,omitempty"` // 完成时间
	Duration    int64       `json:"duration,omitempty"`     // 执行时长（毫秒）
}

// CreateTaskRequest 创建任务请求
// 类似 .NET 的 DTO
type CreateTaskRequest struct {
	Name     string `json:"name" binding:"required"`           // 任务名称
	Type     string `json:"type" binding:"required,oneof=quick normal heavy"` // 任务类型
	Priority int    `json:"priority" binding:"min=1,max=10"`   // 优先级
}

// TaskListResponse 任务列表响应
type TaskListResponse struct {
	Total int           `json:"total"`
	Tasks []*TaskInfo   `json:"tasks"`
}

// TaskInfo 任务简要信息
type TaskInfo struct {
	ID        int        `json:"id"`
	Name      string     `json:"name"`
	Type      string     `json:"type"`
	Status    TaskStatus `json:"status"`
	Progress  float64    `json:"progress"`
	Priority  int        `json:"priority"`
	CreatedAt time.Time  `json:"created_at"`
}
