package controllers

import (
	"net/http"
	errWrap "user-service/common/error"
	"user-service/common/response"
	"user-service/domain/dto"
	"user-service/services"

	"github.com/gin-gonic/gin"
	"github.com/go-playground/validator/v10"
)

type UserController struct {
	service services.IServiceRegistry
}

type IUserController interface {
	Login(*gin.Context)
	Register(*gin.Context)
	Update(*gin.Context)
	GetUserLogin(*gin.Context)
	GetUserByUUID(*gin.Context)
}

func NewUserController(service services.IServiceRegistry) IUserController {
	return &UserController{service: service}
}

var validate = validator.New()

// bindAndValidate membaca body JSON lalu memvalidasinya.
// Kalau gagal, response error langsung dikirim.
func bindAndValidate(ctx *gin.Context, request any) bool {
	if err := ctx.ShouldBindJSON(request); err != nil {
		message := "invalid request body"
		response.HttpResponse(response.ParamHTTPResp{
			Code:    http.StatusBadRequest,
			Err:     err,
			Message: &message,
			Gin:     ctx,
		})
		return false
	}

	if err := validate.Struct(request); err != nil {
		message := http.StatusText(http.StatusUnprocessableEntity)
		response.HttpResponse(response.ParamHTTPResp{
			Code:    http.StatusUnprocessableEntity,
			Err:     err,
			Message: &message,
			Data:    errWrap.ErrValidationResponse(err),
			Gin:     ctx,
		})
		return false
	}

	return true
}

func sendError(ctx *gin.Context, err error) {
	response.HttpResponse(response.ParamHTTPResp{
		Code: http.StatusBadRequest,
		Err:  err,
		Gin:  ctx,
	})
}

func sendSuccess(ctx *gin.Context, code int, data any) {
	response.HttpResponse(response.ParamHTTPResp{
		Code: code,
		Data: data,
		Gin:  ctx,
	})
}

func (u *UserController) Login(ctx *gin.Context) {
	request := &dto.LoginRequest{}
	if !bindAndValidate(ctx, request) {
		return
	}

	user, err := u.service.GetUser().Login(ctx.Request.Context(), request)
	if err != nil {
		sendError(ctx, err)
		return
	}

	response.HttpResponse(response.ParamHTTPResp{
		Code:  http.StatusOK,
		Data:  user.User,
		Token: &user.Token,
		Gin:   ctx,
	})
}

func (u *UserController) Register(ctx *gin.Context) {
	request := &dto.RegisterRequest{}
	if !bindAndValidate(ctx, request) {
		return
	}

	user, err := u.service.GetUser().Register(ctx.Request.Context(), request)
	if err != nil {
		sendError(ctx, err)
		return
	}

	sendSuccess(ctx, http.StatusCreated, user.User)
}

func (u *UserController) Update(ctx *gin.Context) {
	request := &dto.UpdateRequest{}
	if !bindAndValidate(ctx, request) {
		return
	}

	user, err := u.service.GetUser().Update(ctx.Request.Context(), request, ctx.Param("uuid"))
	if err != nil {
		sendError(ctx, err)
		return
	}

	sendSuccess(ctx, http.StatusOK, user)
}

func (u *UserController) GetUserLogin(ctx *gin.Context) {
	user, err := u.service.GetUser().GetUserLogin(ctx.Request.Context())
	if err != nil {
		sendError(ctx, err)
		return
	}

	sendSuccess(ctx, http.StatusOK, user)
}

func (u *UserController) GetUserByUUID(ctx *gin.Context) {
	user, err := u.service.GetUser().GetUserByUUID(ctx.Request.Context(), ctx.Param("uuid"))
	if err != nil {
		sendError(ctx, err)
		return
	}

	sendSuccess(ctx, http.StatusOK, user)
}
