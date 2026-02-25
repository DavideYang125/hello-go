package test

import (
	"bytes"
	"encoding/json"
	"hello-go/internal/model"
	"net/http"
	"net/http/httptest"
	"testing"

	"hello-go/internal/handler"
	"hello-go/internal/repository"
	"hello-go/internal/service"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
)

// TestGetUsers_API 测试获取用户列表 API
// 类似 .NET 的单元测试
func TestGetUsers_API(t *testing.T) {
	// 设置 Gin 为测试模式
	gin.SetMode(gin.TestMode)

	// 设置测试环境
	repo := repository.NewUserRepository()
	svc := service.NewUserService(repo)
	handler := handler.NewUserHandler(svc)

	// 创建测试用户
	svc.CreateUser(&model.UserDTO{
		Name:  "测试用户",
		Email: "test@example.com",
		Age:   25,
	})

	// 创建测试路由
	router := gin.New()
	router.GET("/api/users", handler.GetUsers)

	// 创建测试请求
	req, _ := http.NewRequest("GET", "/api/users", nil)
	w := httptest.NewRecorder()

	// 执行请求
	router.ServeHTTP(w, req)

	// 断言
	assert.Equal(t, http.StatusOK, w.Code)

	var response map[string]interface{}
	json.Unmarshal(w.Body.Bytes(), &response)

	assert.Equal(t, 200, int(response["code"].(float64)))
	assert.NotNil(t, response["data"])
}

// TestCreateUser_API 测试创建用户 API
func TestCreateUser_API(t *testing.T) {
	gin.SetMode(gin.TestMode)

	repo := repository.NewUserRepository()
	svc := service.NewUserService(repo)
	handler := handler.NewUserHandler(svc)

	router := gin.New()
	router.POST("/api/users", handler.CreateUser)

	// 创建测试请求数据
	userDTO := model.UserDTO{
		Name:  "新用户",
		Email: "newuser@example.com",
		Age:   30,
	}

	body, _ := json.Marshal(userDTO)
	req, _ := http.NewRequest("POST", "/api/users", bytes.NewBuffer(body))
	req.Header.Set("Content-Type", "application/json")

	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	// 断言
	assert.Equal(t, http.StatusCreated, w.Code)

	var response map[string]interface{}
	json.Unmarshal(w.Body.Bytes(), &response)

	assert.Equal(t, 201, int(response["code"].(float64)))
	assert.NotNil(t, response["data"])
}
