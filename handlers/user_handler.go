package handlers

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/qmit-pro/go-example/database"
	"github.com/qmit-pro/go-example/models"
)

// GetAllUsers 모든 사용자 조회
func GetAllUsers(c *gin.Context) {
	var users []models.User

	result := database.DB.Find(&users)
	if result.Error != nil {
		c.JSON(http.StatusInternalServerError, models.UsersResponse{
			Success: false,
			Message: "데이터베이스 조회 중 오류가 발생했습니다.",
		})
		return
	}

	c.JSON(http.StatusOK, models.UsersResponse{
		Success: true,
		Data:    users,
	})
}

// GetUserByID 특정 사용자 조회
func GetUserByID(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, models.UserResponse{
			Success: false,
			Message: "잘못된 ID 형식입니다.",
		})
		return
	}

	var user models.User
	result := database.DB.First(&user, id)
	if result.Error != nil {
		c.JSON(http.StatusNotFound, models.UserResponse{
			Success: false,
			Message: "사용자를 찾을 수 없습니다.",
		})
		return
	}

	c.JSON(http.StatusOK, models.UserResponse{
		Success: true,
		Data:    &user,
	})
}

// CreateUser 새 사용자 생성
func CreateUser(c *gin.Context) {
	var req models.CreateUserRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, models.UserResponse{
			Success: false,
			Message: "잘못된 요청 데이터입니다: " + err.Error(),
		})
		return
	}

	// 이메일 중복 확인
	var existingUser models.User
	result := database.DB.Where("email = ?", req.Email).First(&existingUser)
	if result.Error == nil {
		c.JSON(http.StatusConflict, models.UserResponse{
			Success: false,
			Message: "이미 존재하는 이메일입니다.",
		})
		return
	}

	// 새 사용자 생성
	user := models.User{
		Name:  req.Name,
		Email: req.Email,
		Age:   req.Age,
	}

	result = database.DB.Create(&user)
	if result.Error != nil {
		c.JSON(http.StatusInternalServerError, models.UserResponse{
			Success: false,
			Message: "사용자 생성 중 오류가 발생했습니다.",
		})
		return
	}

	c.JSON(http.StatusCreated, models.UserResponse{
		Success: true,
		Message: "사용자가 성공적으로 생성되었습니다.",
		Data:    &user,
	})
}

// UpdateUser 사용자 정보 수정
func UpdateUser(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, models.UserResponse{
			Success: false,
			Message: "잘못된 ID 형식입니다.",
		})
		return
	}

	var req models.UpdateUserRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, models.UserResponse{
			Success: false,
			Message: "잘못된 요청 데이터입니다: " + err.Error(),
		})
		return
	}

	// 사용자 존재 확인 및 업데이트
	var user models.User
	result := database.DB.First(&user, id)
	if result.Error != nil {
		c.JSON(http.StatusNotFound, models.UserResponse{
			Success: false,
			Message: "사용자를 찾을 수 없습니다.",
		})
		return
	}

	// 사용자 정보 업데이트
	user.Name = req.Name
	user.Age = req.Age

	result = database.DB.Save(&user)
	if result.Error != nil {
		c.JSON(http.StatusInternalServerError, models.UserResponse{
			Success: false,
			Message: "사용자 정보 업데이트 중 오류가 발생했습니다.",
		})
		return
	}

	c.JSON(http.StatusOK, models.UserResponse{
		Success: true,
		Message: "사용자 정보가 성공적으로 업데이트되었습니다.",
		Data:    &user,
	})
}

// DeleteUser 사용자 삭제
func DeleteUser(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, models.UserResponse{
			Success: false,
			Message: "잘못된 ID 형식입니다.",
		})
		return
	}

	// 사용자 존재 확인
	var user models.User
	result := database.DB.First(&user, id)
	if result.Error != nil {
		c.JSON(http.StatusNotFound, models.UserResponse{
			Success: false,
			Message: "사용자를 찾을 수 없습니다.",
		})
		return
	}

	// 사용자 삭제 (소프트 삭제)
	result = database.DB.Delete(&user)
	if result.Error != nil {
		c.JSON(http.StatusInternalServerError, models.UserResponse{
			Success: false,
			Message: "사용자 삭제 중 오류가 발생했습니다.",
		})
		return
	}

	c.JSON(http.StatusOK, models.UserResponse{
		Success: true,
		Message: "사용자가 성공적으로 삭제되었습니다.",
	})
}
