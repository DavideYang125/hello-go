package service

import (
	"context"
	"fmt"
	"hello-go/internal/model"
	"log"
	"math/rand"
	"sync"
	"sync/atomic"
	"time"
)

// TaskService 任务管理服务
// 核心并发逻辑
type TaskService struct {
	tasks    map[int]*model.Task       // 任务存储（类似 ConcurrentDictionary）
	nextID   atomic.Int64              // 原子计数器（保证 ID 生成线程安全）
	mu       sync.RWMutex              // 读写锁（保护 tasks 的并发访问）
	workers  chan struct{}             // 并发控制（类似 Semaphore）
	ctx      context.Context           // 全局上下文
	cancel   context.CancelFunc        // 全局取消函数
	wg       sync.WaitGroup            // 等待组（等待所有 goroutine 完成）
}

// NewTaskService 创建任务服务
// maxWorkers: 最大并发任务数（类似线程池大小）
func NewTaskService(maxWorkers int) *TaskService {
	ctx, cancel := context.WithCancel(context.Background())

	return &TaskService{
		tasks:   make(map[int]*model.Task),
		workers: make(chan struct{}, maxWorkers), // 限制最大并发数
		ctx:     ctx,
		cancel:  cancel,
	}
}

// ========== 任务管理方法 ==========

// CreateTask 创建新任务
func (s *TaskService) CreateTask(req *model.CreateTaskRequest) (*model.Task, error) {
	task := &model.Task{
		ID:        int(s.nextID.Add(1)),
		Name:      req.Name,
		Type:      req.Type,
		Status:    model.TaskStatusPending,
		Priority:  req.Priority,
		Progress:  0,
		CreatedAt: time.Now(),
	}

	s.mu.Lock()
	s.tasks[task.ID] = task
	s.mu.Unlock()

	// 启动 goroutine 异步执行任务
	// 类似 .NET 的 Task.Run()
	s.wg.Add(1)
	go s.executeTask(task)

	return task, nil
}

// GetTask 获取任务详情
func (s *TaskService) GetTask(id int) (*model.Task, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	task, exists := s.tasks[id]
	if !exists {
		return nil, fmt.Errorf("task not found")
	}

	return task, nil
}

// GetAllTasks 获取所有任务列表
func (s *TaskService) GetAllTasks() []*model.TaskInfo {
	s.mu.RLock()
	defer s.mu.RUnlock()

	tasks := make([]*model.TaskInfo, 0, len(s.tasks))
	for _, task := range s.tasks {
		tasks = append(tasks, &model.TaskInfo{
			ID:        task.ID,
			Name:      task.Name,
			Type:      task.Type,
			Status:    task.Status,
			Progress:  task.Progress,
			Priority:  task.Priority,
			CreatedAt: task.CreatedAt,
		})
	}

	return tasks
}

// CancelTask 取消任务
func (s *TaskService) CancelTask(id int) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	task, exists := s.tasks[id]
	if !exists {
		return fmt.Errorf("task not found")
	}

	if task.Status == model.TaskStatusRunning {
		task.Status = model.TaskStatusCancelled
		now := time.Now()
		task.CompletedAt = &now
	}

	return nil
}

// GetStats 获取任务统计信息
func (s *TaskService) GetStats() map[string]int {
	s.mu.RLock()
	defer s.mu.RUnlock()

	stats := map[string]int{
		"total":     len(s.tasks),
		"pending":   0,
		"running":   0,
		"completed": 0,
		"failed":    0,
		"cancelled": 0,
	}

	for _, task := range s.tasks {
		stats[string(task.Status)]++
	}

	return stats
}

// Shutdown 优雅关闭服务
// 类似 .NET 的 IHost.WaitForShutdownAsync()
func (s *TaskService) Shutdown(timeout time.Duration) {
	log.Println("Shutting down task service...")

	// 取消所有待执行任务
	s.cancel()

	// 等待所有运行中的任务完成或超时
	done := make(chan struct{})
	go func() {
		s.wg.Wait()
		close(done)
	}()

	select {
	case <-done:
		log.Println("All tasks completed gracefully")
	case <-time.After(timeout):
		log.Println("Shutdown timeout, forcing exit")
	}
}

// ========== 核心并发逻辑 ==========

// executeTask 执行任务（在独立的 goroutine 中运行）
// 这是展示 Go 并发特性的核心方法
func (s *TaskService) executeTask(task *model.Task) {
	defer s.wg.Done() // 任务结束时通知 WaitGroup

	// 获取 worker 令牌（限制并发数）
	// 类似 .NET 的 SemaphoreSlim.Wait()
	select {
	case s.workers <- struct{}{}:
		defer func() { <-s.workers }() // 释放令牌
	case <-s.ctx.Done():
		// 服务已关闭
		return
	}

	// 更新任务状态为运行中
	s.updateTaskStatus(task.ID, model.TaskStatusRunning)
	now := time.Now()
	task.StartedAt = &now

	// 模拟任务执行
	result, err := s.simulateWork(task)

	// 更新任务最终状态
	completedAt := time.Now()
	duration := completedAt.Sub(*task.StartedAt).Milliseconds()

	s.mu.Lock()
	task.CompletedAt = &completedAt
	task.Duration = duration

	if err != nil {
		task.Status = model.TaskStatusFailed
		task.Error = err.Error()
		log.Printf("Task %d failed: %v", task.ID, err)
	} else if task.Status == model.TaskStatusCancelled {
		log.Printf("Task %d was cancelled", task.ID)
	} else {
		task.Status = model.TaskStatusCompleted
		task.Result = result
		task.Progress = 100
		log.Printf("Task %d completed in %dms", task.ID, duration)
	}
	s.mu.Unlock()
}

// simulateWork 模拟不同类型的工作负载
func (s *TaskService) simulateWork(task *model.Task) (interface{}, error) {
	var duration time.Duration
	var steps int

	// 根据任务类型决定执行时间和步骤数
	switch task.Type {
	case "quick":
		duration = 2 * time.Second
		steps = 5
	case "normal":
		duration = 5 * time.Second
		steps = 10
	case "heavy":
		duration = 10 * time.Second
		steps = 20
	default:
		return nil, fmt.Errorf("unknown task type: %s", task.Type)
	}

	stepDuration := duration / time.Duration(steps)

	// 分步执行，每步更新进度
	// 展示如何在 goroutine 中长时间运行并定期更新状态
	for i := 0; i < steps; i++ {
		select {
		case <-s.ctx.Done():
			// 服务关闭，取消任务
			return nil, context.Canceled
		case <-time.After(stepDuration):
			// 检查任务是否被手动取消
			s.mu.RLock()
			status := task.Status
			s.mu.RUnlock()

			if status == model.TaskStatusCancelled {
				return nil, fmt.Errorf("task cancelled by user")
			}

			// 更新进度
			progress := float64(i+1) / float64(steps) * 100
			s.updateTaskProgress(task.ID, progress)
		}
	}

	// 返回模拟结果
	result := map[string]interface{}{
		"message":      "Task completed successfully",
		"processed_at": time.Now().Format(time.RFC3339),
		"random_value": rand.Intn(1000),
	}

	return result, nil
}

// updateTaskStatus 更新任务状态
func (s *TaskService) updateTaskStatus(id int, status model.TaskStatus) {
	s.mu.Lock()
	defer s.mu.Unlock()

	if task, exists := s.tasks[id]; exists {
		task.Status = status
	}
}

// updateTaskProgress 更新任务进度
func (s *TaskService) updateTaskProgress(id int, progress float64) {
	s.mu.Lock()
	defer s.mu.Unlock()

	if task, exists := s.tasks[id]; exists {
		task.Progress = progress
	}
}

// ========== 批量操作（展示并发控制）==========

// CreateBatchTasks 批量创建任务
// 展示如何控制 goroutine 的并发数量
func (s *TaskService) CreateBatchTasks(requests []*model.CreateTaskRequest) ([]*model.Task, []error) {
	var (
		tasks  []*model.Task
		errors []error
		mu     sync.Mutex
		wg     sync.WaitGroup
	)

	// 使用 semaphore 控制并发创建速度
	sem := make(chan struct{}, 10) // 最多 10 个并发创建

	for _, req := range requests {
		wg.Add(1)
		sem <- struct{}{} // 获取令牌

		go func(r *model.CreateTaskRequest) {
			defer wg.Done()
			defer func() { <-sem }() // 释放令牌

			task, err := s.CreateTask(r)
			if err != nil {
				mu.Lock()
				errors = append(errors, err)
				mu.Unlock()
				return
			}

			mu.Lock()
			tasks = append(tasks, task)
			mu.Unlock()
		}(req)
	}

	wg.Wait()
	return tasks, errors
}
