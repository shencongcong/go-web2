package handlers

import (
	"bytes"
	"encoding/json"
	"go-web/config"
	"go-web/models"
	"net/http"
	"net/http/httptest"
	"strconv"
	"testing"

	"github.com/gin-gonic/gin"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

func setupTestDB(t *testing.T) {
	db, err := gorm.Open(sqlite.Open("file::memory:"), &gorm.Config{
		Logger: logger.Default.LogMode(logger.Silent),
	})
	if err != nil {
		t.Fatalf("Failed to connect test database: %v", err)
	}

	if err := db.AutoMigrate(&models.User{}); err != nil {
		t.Fatalf("Failed to migrate: %v", err)
	}

	config.DB = db
}

func setupTestRouter() *gin.Engine {
	gin.SetMode(gin.TestMode)
	r := gin.New()

	api := r.Group("/api")
	{
		users := api.Group("/users")
		{
			users.POST("", CreateUser)
			users.GET("", ListUsers)
			users.GET("/:id", GetUser)
			users.PUT("/:id", UpdateUser)
			users.DELETE("/:id", DeleteUser)
		}
	}

	return r
}

func TestCreateUser(t *testing.T) {
	setupTestDB(t)
	router := setupTestRouter()

	tests := []struct {
		name       string
		body       map[string]interface{}
		wantStatus int
		wantErr    bool
	}{
		{
			name: "正常创建用户",
			body: map[string]interface{}{
				"username": "testuser",
				"password": "123456",
				"email":    "test@example.com",
			},
			wantStatus: http.StatusOK,
			wantErr:    false,
		},
		{
			name: "用户名太短",
			body: map[string]interface{}{
				"username": "ab",
				"password": "123456",
			},
			wantStatus: http.StatusOK,
			wantErr:    true,
		},
		{
			name: "密码太短",
			body: map[string]interface{}{
				"username": "testuser2",
				"password": "123",
			},
			wantStatus: http.StatusOK,
			wantErr:    true,
		},
		{
			name: "邮箱格式错误",
			body: map[string]interface{}{
				"username": "testuser3",
				"password": "123456",
				"email":    "invalid-email",
			},
			wantStatus: http.StatusOK,
			wantErr:    true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			body, _ := json.Marshal(tt.body)
			req, _ := http.NewRequest(http.MethodPost, "/api/users", bytes.NewBuffer(body))
			req.Header.Set("Content-Type", "application/json")
			w := httptest.NewRecorder()
			router.ServeHTTP(w, req)

			if w.Code != tt.wantStatus {
				t.Errorf("CreateUser() status = %v, want %v", w.Code, tt.wantStatus)
			}

			var resp Response
			json.Unmarshal(w.Body.Bytes(), &resp)
			if tt.wantErr && resp.Code == 0 {
				t.Errorf("CreateUser() expected error, got success")
			}
			if !tt.wantErr && resp.Code != 0 {
				t.Errorf("CreateUser() unexpected error: %s", resp.Message)
			}
		})
	}
}

func TestGetUser(t *testing.T) {
	setupTestDB(t)
	router := setupTestRouter()

	user := models.User{
		Username: "getuser",
		Password: "hashedpassword",
		Email:    strPtr("get@example.com"),
		Status:   1,
	}
	config.DB.Create(&user)

	t.Run("获取存在的用户", func(t *testing.T) {
		req, _ := http.NewRequest(http.MethodGet, "/api/users/"+strconv.FormatUint(uint64(user.ID), 10), nil)
		w := httptest.NewRecorder()
		router.ServeHTTP(w, req)

		if w.Code != http.StatusOK {
			t.Errorf("GetUser() status = %v, want %v", w.Code, http.StatusOK)
		}

		var resp Response
		json.Unmarshal(w.Body.Bytes(), &resp)
		if resp.Code != 0 {
			t.Errorf("GetUser() error: %s", resp.Message)
		}
	})

	t.Run("获取不存在的用户", func(t *testing.T) {
		req, _ := http.NewRequest(http.MethodGet, "/api/users/99999", nil)
		w := httptest.NewRecorder()
		router.ServeHTTP(w, req)

		var resp Response
		json.Unmarshal(w.Body.Bytes(), &resp)
		if resp.Code == 0 {
			t.Error("GetUser() expected error for non-existent user")
		}
	})

	t.Run("无效的ID", func(t *testing.T) {
		req, _ := http.NewRequest(http.MethodGet, "/api/users/invalid", nil)
		w := httptest.NewRecorder()
		router.ServeHTTP(w, req)

		var resp Response
		json.Unmarshal(w.Body.Bytes(), &resp)
		if resp.Code == 0 {
			t.Error("GetUser() expected error for invalid ID")
		}
	})
}

func TestListUsers(t *testing.T) {
	setupTestDB(t)
	router := setupTestRouter()

	for i := 1; i <= 15; i++ {
		user := models.User{
			Username: "listuser" + strconv.Itoa(i),
			Password: "hashedpassword",
			Status:   1,
		}
		if i%2 == 0 {
			user.Email = strPtr("list" + strconv.Itoa(i) + "@example.com")
		}
		config.DB.Create(&user)
	}

	tests := []struct {
		name       string
		query      string
		wantCount  int
		wantStatus int
	}{
		{
			name:       "第一页",
			query:      "?page=1&page_size=10",
			wantCount:  10,
			wantStatus: http.StatusOK,
		},
		{
			name:       "第二页",
			query:      "?page=2&page_size=10",
			wantCount:  5,
			wantStatus: http.StatusOK,
		},
		{
			name:       "按用户名搜索",
			query:      "?username=listuser5",
			wantCount:  1,
			wantStatus: http.StatusOK,
		},
		{
			name:       "默认分页",
			query:      "",
			wantCount:  10,
			wantStatus: http.StatusOK,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req, _ := http.NewRequest(http.MethodGet, "/api/users"+tt.query, nil)
			w := httptest.NewRecorder()
			router.ServeHTTP(w, req)

			if w.Code != tt.wantStatus {
				t.Errorf("ListUsers() status = %v, want %v", w.Code, tt.wantStatus)
			}

			var resp Response
			json.Unmarshal(w.Body.Bytes(), &resp)
			if resp.Code != 0 {
				t.Errorf("ListUsers() error: %s", resp.Message)
				return
			}

			data := resp.Data.(map[string]interface{})
			list := data["list"].([]interface{})
			if len(list) != tt.wantCount {
				t.Errorf("ListUsers() count = %v, want %v", len(list), tt.wantCount)
			}
		})
	}
}

func TestUpdateUser(t *testing.T) {
	setupTestDB(t)
	router := setupTestRouter()

	user := models.User{
		Username: "updateuser",
		Password: "hashedpassword",
		Email:    strPtr("update@example.com"),
		Status:   1,
	}
	config.DB.Create(&user)

	t.Run("更新用户信息", func(t *testing.T) {
		body := map[string]interface{}{
			"nickname": "新昵称",
			"phone":    strPtr("13800138000"),
		}
		jsonBody, _ := json.Marshal(body)

		req, _ := http.NewRequest(http.MethodPut, "/api/users/"+strconv.FormatUint(uint64(user.ID), 10), bytes.NewBuffer(jsonBody))
		req.Header.Set("Content-Type", "application/json")
		w := httptest.NewRecorder()
		router.ServeHTTP(w, req)

		var resp Response
		json.Unmarshal(w.Body.Bytes(), &resp)
		if resp.Code != 0 {
			t.Errorf("UpdateUser() error: %s", resp.Message)
		}

		var updatedUser models.User
		config.DB.First(&updatedUser, user.ID)
		if updatedUser.Nickname == nil || *updatedUser.Nickname != "新昵称" {
			t.Error("UpdateUser() nickname not updated")
		}
	})

	t.Run("更新状态", func(t *testing.T) {
		body := map[string]interface{}{
			"status": 0,
		}
		jsonBody, _ := json.Marshal(body)

		req, _ := http.NewRequest(http.MethodPut, "/api/users/"+strconv.FormatUint(uint64(user.ID), 10), bytes.NewBuffer(jsonBody))
		req.Header.Set("Content-Type", "application/json")
		w := httptest.NewRecorder()
		router.ServeHTTP(w, req)

		var resp Response
		json.Unmarshal(w.Body.Bytes(), &resp)
		if resp.Code != 0 {
			t.Errorf("UpdateUser() error: %s", resp.Message)
		}

		var updatedUser models.User
		config.DB.First(&updatedUser, user.ID)
		if updatedUser.Status != 0 {
			t.Error("UpdateUser() status not updated")
		}
	})

	t.Run("更新不存在的用户", func(t *testing.T) {
		body := map[string]interface{}{
			"nickname": "测试",
		}
		jsonBody, _ := json.Marshal(body)

		req, _ := http.NewRequest(http.MethodPut, "/api/users/99999", bytes.NewBuffer(jsonBody))
		req.Header.Set("Content-Type", "application/json")
		w := httptest.NewRecorder()
		router.ServeHTTP(w, req)

		var resp Response
		json.Unmarshal(w.Body.Bytes(), &resp)
		if resp.Code == 0 {
			t.Error("UpdateUser() expected error for non-existent user")
		}
	})
}

func TestDeleteUser(t *testing.T) {
	setupTestDB(t)
	router := setupTestRouter()

	t.Run("删除用户", func(t *testing.T) {
		user := models.User{
			Username: "deleteuser",
			Password: "hashedpassword",
			Status:   1,
		}
		config.DB.Create(&user)

		req, _ := http.NewRequest(http.MethodDelete, "/api/users/"+strconv.FormatUint(uint64(user.ID), 10), nil)
		w := httptest.NewRecorder()
		router.ServeHTTP(w, req)

		var resp Response
		json.Unmarshal(w.Body.Bytes(), &resp)
		if resp.Code != 0 {
			t.Errorf("DeleteUser() error: %s", resp.Message)
		}

		var deletedUser models.User
		result := config.DB.Unscoped().First(&deletedUser, user.ID)
		if result.Error != nil {
			t.Error("DeleteUser() record should exist (soft delete)")
		}
		if deletedUser.DeletedAt.Valid == false {
			t.Error("DeleteUser() should soft delete user")
		}
	})

	t.Run("删除不存在的用户", func(t *testing.T) {
		req, _ := http.NewRequest(http.MethodDelete, "/api/users/99999", nil)
		w := httptest.NewRecorder()
		router.ServeHTTP(w, req)

		var resp Response
		json.Unmarshal(w.Body.Bytes(), &resp)
		if resp.Code == 0 {
			t.Error("DeleteUser() expected error for non-existent user")
		}
	})
}

func strPtr(s string) *string {
	return &s
}
