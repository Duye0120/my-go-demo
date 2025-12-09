package handler

import (
	"time"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"

	"my-go-demo/pkg/response"
)

const jwtSecret = "change_me_to_strong_secret" // 生产环境一定要放配置

type AuthHandler struct{}

func NewAuthHandler() *AuthHandler {
	return &AuthHandler{}
}

type LoginRequest struct {
	Username string `json:"username" binding:"required"`
	Password string `json:"password" binding:"required"`
}

func (h *AuthHandler) Login(c *gin.Context) {
	var req LoginRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Fail(c, response.CodeBadRequest, "invalid params")
		return
	}

	// 这里先写死，后面可以接上真正的用户表
	if !(req.Username == "admin" && req.Password == "123456") {
		response.Fail(c, response.CodeBadRequest, "username or password incorrect")
		return
	}

	// 生成 JWT
	tokenStr, err := generateToken(1, req.Username)
	if err != nil {
		response.Fail(c, response.CodeServerError, "generate token failed")
		return
	}

	response.Success(c, gin.H{
		"token": tokenStr,
	})
}

func generateToken(userID uint64, username string) (string, error) {
	claims := jwt.MapClaims{
		"user_id":  userID,
		"username": username,
		"exp":      time.Now().Add(24 * time.Hour).Unix(), // 过期时间
		"iat":      time.Now().Unix(),                     // 签发时间
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString([]byte(jwtSecret))
}
