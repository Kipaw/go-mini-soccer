package middlewares

import (
	"context"
	"crypto/subtle"
	"field-service/clients"
	"field-service/common/response"
	"field-service/common/util"
	"field-service/config"
	"field-service/constants"
	errConstant "field-service/constants/error"
	"fmt"
	"net/http"
	"slices"
	"strings"

	"github.com/didip/tollbooth"
	"github.com/didip/tollbooth/limiter"
	"github.com/gin-gonic/gin"
	"github.com/sirupsen/logrus"
)

func abort(c *gin.Context, code int, err error) {
	c.AbortWithStatusJSON(code, response.Response{
		Status:  constants.Error,
		Message: err.Error(),
	})
}

func HandlePanic() gin.HandlerFunc {
	return func(c *gin.Context) {
		defer func() {
			if r := recover(); r != nil {
				logrus.Errorf("Recovered from panic: %v", r)
				abort(c, http.StatusInternalServerError, errConstant.ErrInternalServerError)
			}
		}()
		c.Next()
	}
}

func RateLimiter(lmt *limiter.Limiter) gin.HandlerFunc {
	return func(c *gin.Context) {
		if err := tollbooth.LimitByRequest(lmt, c.Writer, c.Request); err != nil {
			abort(c, http.StatusTooManyRequests, errConstant.ErrTooManyRequests)
			return
		}
		c.Next()
	}
}

func validateAPIKey(c *gin.Context) error {
	expected := util.GenerateSHA256(fmt.Sprintf("%s:%s:%s",
		c.GetHeader(constants.XServiceName),
		config.Config.SignatureKey,
		c.GetHeader(constants.XRequestAt),
	))

	if subtle.ConstantTimeCompare([]byte(c.GetHeader(constants.XApiKey)), []byte(expected)) != 1 {
		return errConstant.ErrUnauthorized
	}
	return nil
}

func CheckRole(roles []string, client clients.IClientRegistry) gin.HandlerFunc {
	return func(c *gin.Context) {
		user, err := client.GetUser().GetUserByToken(c.Request.Context())
		if err != nil {
			abort(c, http.StatusUnauthorized, errConstant.ErrUnauthorized)
			return
		}

		if !slices.Contains(roles, user.Role) {
			abort(c, http.StatusForbidden, errConstant.ErrForbidden)
			return
		}
		c.Next()
	}
}

func Authenticate() gin.HandlerFunc {
	return func(c *gin.Context) {
		logrus.Infof("cek: bearer=%t service=%q requestAt=%q panjangKey=%d keyCocok=%t",
			strings.HasPrefix(c.GetHeader(constants.Authorization), "Bearer "),
			c.GetHeader(constants.XServiceName),
			c.GetHeader(constants.XRequestAt),
			len(c.GetHeader(constants.XApiKey)),
			validateAPIKey(c) == nil)

		token, ok := strings.CutPrefix(c.GetHeader(constants.Authorization), "Bearer ")
		if !ok || token == "" {
			abort(c, http.StatusUnauthorized, errConstant.ErrUnauthorized)
			return
		}

		if err := validateAPIKey(c); err != nil {
			abort(c, http.StatusUnauthorized, err)
			return
		}

		ctx := context.WithValue(c.Request.Context(), constants.Token, token)
		c.Request = c.Request.WithContext(ctx)
		c.Next()
	}
}

func AuthenticateWithoutToken() gin.HandlerFunc {
	return func(c *gin.Context) {
		if err := validateAPIKey(c); err != nil {
			abort(c, http.StatusUnauthorized, err)
			return
		}
		c.Next()
	}
}
