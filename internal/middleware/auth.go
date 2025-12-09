package middleware

import (
	"errors"
	"my-go-demo/pkg/response"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
)

const jwtSecret = "change_me_to_strong_secret" // 保持一致，后续抽到配置里

func Auth() gin.HandlerFunc {
	return func(c *gin.Context) {
		tokenStr := extractTokenFromHeader(c)
		if tokenStr == "" {
			response.Fail(c, response.CodeBadRequest, "missing or invalid token")
			c.Abort()
			return
		}
		claims, err := parseToken(tokenStr)
		if err != nil {
			response.Fail(c, response.CodeBadRequest, "invalid token"+err.Error())
			c.Abort()
			return
		}
		// 把 token 里的信息塞进 context，后面 handler 可以用
		if userID, ok := claims["user_id"]; ok {
			c.Set("user_id", userID)
		}
		if username, ok := claims["username"]; ok {
			c.Set("username", username)
		}

		c.Next()
	}
}

func extractTokenFromHeader(c *gin.Context) string {
	// 优先从 Authorization: Bearer xxx 取
	authHeader := c.GetHeader("Authorization")
	if authHeader == "" {
		return ""
	}
	parts := strings.SplitN(authHeader, " ", 2)
	if len(parts) != 2 || !strings.EqualFold(parts[0], "Bearer") {
		return ""
	}
	return parts[1]
}

func parseToken(tokenStr string) (jwt.MapClaims, error) {
	token, err := jwt.Parse(tokenStr, func(t *jwt.Token) (interface{}, error) {
		if _, ok := t.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, errors.New("unexpected signing method")
		}
		return []byte(jwtSecret), nil
	})
	if err != nil {
		return nil, err
	}
	if !token.Valid {
		return nil, errors.New("invalid token")
	}
	claims, ok := token.Claims.(jwt.MapClaims)
	if !ok {
		return nil, errors.New("invalid token claims")
	}
	return claims, nil
}
