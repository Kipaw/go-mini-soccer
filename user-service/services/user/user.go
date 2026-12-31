package services

import (
	"context"
	"errors"
	"strings"
	"time"
	"user-service/config"
	"user-service/constants"
	errConstant "user-service/constants/error"
	"user-service/domain/dto"
	"user-service/domain/models"
	"user-service/repositories"

	"github.com/golang-jwt/jwt/v5"
	"golang.org/x/crypto/bcrypt"
)

type UserService struct {
	repository repositories.IRepositoryRegistry
}

type IUserService interface {
	Login(context.Context, *dto.LoginRequest) (*dto.LoginResponse, error)
	Register(context.Context, *dto.RegisterRequest) (*dto.RegisterResponse, error)
	Update(context.Context, *dto.UpdateRequest, string) (*dto.UserResponse, error)
	GetUserLogin(context.Context) (*dto.UserResponse, error)
	GetUserByUUID(context.Context, string) (*dto.UserResponse, error)
}

type Claims struct {
	User *dto.UserResponse
	jwt.RegisteredClaims
}

func NewUserService(repository repositories.IRepositoryRegistry) IUserService {
	return &UserService{repository: repository}
}

func toUserResponse(user *models.User) dto.UserResponse {
	return dto.UserResponse{
		UUID:        user.UUID,
		Name:        user.Name,
		Username:    user.Username,
		PhoneNumber: user.PhoneNumber,
		Email:       user.Email,
		Role:        strings.ToLower(user.Role.Code),
	}
}

func (u *UserService) Login(ctx context.Context, req *dto.LoginRequest) (*dto.LoginResponse, error) {
	user, err := u.repository.GetUser().FindByUsername(ctx, req.Username)
	if errors.Is(err, errConstant.ErrUserNotFound) {
		return nil, errConstant.ErrInvalidCredentials
	}
	if err != nil {
		return nil, err
	}

	if bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(req.Password)) != nil {
		return nil, errConstant.ErrInvalidCredentials
	}

	data := toUserResponse(user)
	expiration := time.Now().Add(time.Duration(config.Config.JwtExpirationTime) * time.Minute)
	claims := &Claims{
		User: &data,
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(expiration),
		},
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	tokenString, err := token.SignedString([]byte(config.Config.JwtSecretKey))
	if err != nil {
		return nil, err
	}

	return &dto.LoginResponse{User: data, Token: tokenString}, nil
}

func (u *UserService) checkUsername(ctx context.Context, username string) error {
	_, err := u.repository.GetUser().FindByUsername(ctx, username)
	if errors.Is(err, errConstant.ErrUserNotFound) {
		return nil
	}
	if err != nil {
		return err
	}
	return errConstant.ErrUsernameExist
}

func (u *UserService) checkEmail(ctx context.Context, email string) error {
	_, err := u.repository.GetUser().FindByEmail(ctx, email)
	if errors.Is(err, errConstant.ErrUserNotFound) {
		return nil
	}
	if err != nil {
		return err
	}
	return errConstant.ErrEmailExist
}

func (u *UserService) Register(ctx context.Context, req *dto.RegisterRequest) (*dto.RegisterResponse, error) {
	if req.Password != req.ConfirmPassword {
		return nil, errConstant.ErrPasswordDoesNotMatch
	}
	if err := u.checkUsername(ctx, req.Username); err != nil {
		return nil, err
	}
	if err := u.checkEmail(ctx, req.Email); err != nil {
		return nil, err
	}

	hashed, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
	if err != nil {
		return nil, err
	}

	user, err := u.repository.GetUser().Register(ctx, &dto.RegisterRequest{
		Name:        req.Name,
		Username:    req.Username,
		Password:    string(hashed),
		PhoneNumber: req.PhoneNumber,
		Email:       req.Email,
		RoleID:      constants.Customer,
	})
	if err != nil {
		return nil, err
	}

	data := toUserResponse(user)
	data.Role = "customer"
	return &dto.RegisterResponse{User: data}, nil
}

func (u *UserService) Update(ctx context.Context, req *dto.UpdateRequest, uuid string) (*dto.UserResponse, error) {
	user, err := u.repository.GetUser().FindByUUID(ctx, uuid)
	if err != nil {
		return nil, err
	}

	if req.Username != "" && req.Username != user.Username {
		if err := u.checkUsername(ctx, req.Username); err != nil {
			return nil, err
		}
	}
	if req.Email != "" && req.Email != user.Email {
		if err := u.checkEmail(ctx, req.Email); err != nil {
			return nil, err
		}
	}

	var password string // kosong = password tidak diubah
	if req.Password != nil {
		if req.ConfirmPassword == nil || *req.Password != *req.ConfirmPassword {
			return nil, errConstant.ErrPasswordDoesNotMatch
		}
		hashed, err := bcrypt.GenerateFromPassword([]byte(*req.Password), bcrypt.DefaultCost)
		if err != nil {
			return nil, err
		}
		password = string(hashed)
	}

	result, err := u.repository.GetUser().Update(ctx, &dto.UpdateRequest{
		Name:        req.Name,
		Username:    req.Username,
		Password:    &password,
		Email:       req.Email,
		PhoneNumber: req.PhoneNumber,
	}, uuid)
	if err != nil {
		return nil, err
	}

	data := toUserResponse(result)
	return &data, nil
}

func (u *UserService) GetUserLogin(ctx context.Context) (*dto.UserResponse, error) {
	userLogin, ok := ctx.Value(constants.UserLogin).(*dto.UserResponse)
	if !ok {
		return nil, errConstant.ErrUserNotFound
	}
	data := *userLogin
	return &data, nil
}

func (u *UserService) GetUserByUUID(ctx context.Context, uuid string) (*dto.UserResponse, error) {
	user, err := u.repository.GetUser().FindByUUID(ctx, uuid)
	if err != nil {
		return nil, err
	}
	data := toUserResponse(user)
	return &data, nil
}
