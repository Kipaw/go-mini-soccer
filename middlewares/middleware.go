package middlewares

import (
	"context"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/hex"
	"fmt"
	"net/http"
	"strings"
	"user-service/common/response"
	"user-service/config"
	"user-service/constants"
	errConstant "user-service/constants/error"
	"user-service/domain/dto"
	services "user-service/services/user"

	"github.com/didip/tollbooth"
	"github.com/didip/tollbooth/limiter"
	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
	"github.com/sirupsen/logrus"
)

func HandlePanic() gin.HandlerFunc {
	return func(c *gin.Context) {
		defer func() {
			if r := recover(); r != nil {
				logrus.Errorf("Recovered from panic: %v", r)
				c.AbortWithStatusJSON(http.StatusInternalServerError, response.Response{
					Status:  constants.Error,
					Message: errConstant.ErrInternalServerError.Error(),
				})
			}
		}()
		c.Next()
	}
}

func RateLimiter(lmt *limiter.Limiter) gin.HandlerFunc {
	return func(c *gin.Context) {
		if err := tollbooth.LimitByRequest(lmt, c.Writer, c.Request); err != nil {
			c.AbortWithStatusJSON(http.StatusTooManyRequests, response.Response{
				Status:  constants.Error,
				Message: errConstant.ErrTooManyRequests.Error(),
			})
			return
		}
		c.Next()
	}
}

func extractBearerToken(token string) string {
	parts := strings.Split(token, " ")
	if len(parts) == 2 && parts[0] == "Bearer" {
		return parts[1]
	}
	return ""
}

func responseUnauthorized(c *gin.Context, message string) {
	c.AbortWithStatusJSON(http.StatusUnauthorized, response.Response{
		Status:  constants.Error,
		Message: message,
	})
}

func validateAPIKey(c *gin.Context) error {
	apiKey := c.GetHeader(constants.XApiKey)
	requestAt := c.GetHeader(constants.XRequestAt)
	serviceName := c.GetHeader(constants.XServiceName)

	validateKey := fmt.Sprintf("%s:%s:%s", serviceName, config.Config.SignatureKey, requestAt)
	hash := sha256.Sum256([]byte(validateKey))
	resultHash := hex.EncodeToString(hash[:])

	if subtle.ConstantTimeCompare([]byte(apiKey), []byte(resultHash)) != 1 {
		return errConstant.ErrUnauthorized
	}
	return nil
}

func validateBearerToken(c *gin.Context, token string) error {
	tokenString := extractBearerToken(token)
	if tokenString == "" {
		return errConstant.ErrUnauthorized
	}

	claims := &services.Claims{}
	tokenJwt, err := jwt.ParseWithClaims(tokenString, claims, func(t *jwt.Token) (interface{}, error) {
		if _, ok := t.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, errConstant.ErrInvalidToken
		}
		return []byte(config.Config.JwtSecretKey), nil
	}, jwt.WithExpirationRequired())

	if err != nil || !tokenJwt.Valid || claims.User == nil {
		return errConstant.ErrUnauthorized
	}

	ctx := context.WithValue(c.Request.Context(), constants.UserLogin, claims.User)
	c.Request = c.Request.WithContext(ctx)
	c.Set(constants.Token, token)
	return nil
}

func Authenticate() gin.HandlerFunc {
	return func(c *gin.Context) {
		token := c.GetHeader(constants.Authorization)
		if err := validateBearerToken(c, token); err != nil {
			responseUnauthorized(c, err.Error())
			return
		}

		if err := validateAPIKey(c); err != nil {
			responseUnauthorized(c, err.Error())
			return
		}

		c.Next()
	}
}

func AuthorizeOwnerOrAdmin() gin.HandlerFunc {
	return func(c *gin.Context) {
		user, ok := c.Request.Context().Value(constants.UserLogin).(*dto.UserResponse)
		if !ok || (user.Role != "admin" && user.UUID.String() != c.Param("uuid")) {
			c.AbortWithStatusJSON(http.StatusForbidden, response.Response{
				Status:  constants.Error,
				Message: http.StatusText(http.StatusForbidden),
			})
			return
		}
		c.Next()
	}
}
