package handlers

import (
	"go-web/config"
	"go-web/models"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"golang.org/x/crypto/bcrypt"
)

type Response struct {
	Code    int         `json:"code"`
	Message string      `json:"message"`
	Data    interface{} `json:"data,omitempty"`
}

func Success(c *gin.Context, data interface{}) {
	c.JSON(http.StatusOK, Response{
		Code:    0,
		Message: "success",
		Data:    data,
	})
}

func Fail(c *gin.Context, code int, message string) {
	c.JSON(http.StatusOK, Response{
		Code:    code,
		Message: message,
	})
}

// CreateUser 创建用户
func CreateUser(c *gin.Context) {
	var req models.UserCreateRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		Fail(c, 400, err.Error())
		return
	}

	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
	if err != nil {
		Fail(c, 500, "密码加密失败")
		return
	}

	user := models.User{
		Username: req.Username,
		Password: string(hashedPassword),
		Email:    req.Email,
		Phone:    req.Phone,
		Nickname: req.Nickname,
		Status:   1,
	}

	if err := config.DB.Create(&user).Error; err != nil {
		Fail(c, 500, "创建用户失败: "+err.Error())
		return
	}

	Success(c, user.ToResponse())
}

// GetUser 获取单个用户
func GetUser(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		Fail(c, 400, "无效的用户ID")
		return
	}

	var user models.User
	if err := config.DB.First(&user, id).Error; err != nil {
		Fail(c, 404, "用户不存在")
		return
	}

	Success(c, user.ToResponse())
}

// ListUsers 获取用户列表
func ListUsers(c *gin.Context) {
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("page_size", "10"))
	username := c.Query("username")
	status := c.Query("status")

	if page < 1 {
		page = 1
	}
	if pageSize < 1 || pageSize > 100 {
		pageSize = 10
	}

	var users []models.User
	var total int64

	db := config.DB.Model(&models.User{})
	if username != "" {
		db = db.Where("username LIKE ?", "%"+username+"%")
	}
	if status != "" {
		db = db.Where("status = ?", status)
	}

	db.Count(&total)
	offset := (page - 1) * pageSize
	if err := db.Offset(offset).Limit(pageSize).Order("id DESC").Find(&users).Error; err != nil {
		Fail(c, 500, "查询失败")
		return
	}

	var responses []models.UserResponse
	for _, u := range users {
		responses = append(responses, u.ToResponse())
	}

	Success(c, gin.H{
		"list":      responses,
		"total":     total,
		"page":      page,
		"page_size": pageSize,
	})
}

// UpdateUser 更新用户
func UpdateUser(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		Fail(c, 400, "无效的用户ID")
		return
	}

	var user models.User
	if err := config.DB.First(&user, id).Error; err != nil {
		Fail(c, 404, "用户不存在")
		return
	}

	var req models.UserUpdateRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		Fail(c, 400, err.Error())
		return
	}

	updates := make(map[string]interface{})
	if req.Email != nil {
		updates["email"] = req.Email
	}
	if req.Phone != nil {
		updates["phone"] = req.Phone
	}
	if req.Nickname != nil {
		updates["nickname"] = req.Nickname
	}
	if req.Avatar != nil {
		updates["avatar"] = req.Avatar
	}
	if req.Status != nil {
		updates["status"] = req.Status
	}

	if len(updates) > 0 {
		if err := config.DB.Model(&user).Updates(updates).Error; err != nil {
			Fail(c, 500, "更新失败: "+err.Error())
			return
		}
	}

	config.DB.First(&user, id)
	Success(c, user.ToResponse())
}

// DeleteUser 删除用户
func DeleteUser(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		Fail(c, 400, "无效的用户ID")
		return
	}

	result := config.DB.Delete(&models.User{}, id)
	if result.Error != nil {
		Fail(c, 500, "删除失败")
		return
	}
	if result.RowsAffected == 0 {
		Fail(c, 404, "用户不存在")
		return
	}

	Success(c, nil)
}
