package clients

import (
	"context"
	"field-service/clients/config"
	"field-service/common/util"
	config2 "field-service/config"
	"field-service/constants"
	errConstant "field-service/constants/error"
	"fmt"
	"net/http"
	"time"
)

type UserClient struct {
	client config.IClientConfig
}

type IUserClient interface {
	GetUserByToken(context.Context) (*UserData, error)
}

func NewUserClient(client config.IClientConfig) IUserClient {
	return &UserClient{client: client}
}

func (u *UserClient) GetUserByToken(ctx context.Context) (*UserData, error) {
	token, ok := ctx.Value(constants.Token).(string)
	if !ok || token == "" {
		return nil, errConstant.ErrUnauthorized
	}

	unixTime := time.Now().Unix()
	apiKey := util.GenerateSHA256(fmt.Sprintf("%s:%s:%d",
		config2.Config.AppName,
		u.client.SignatureKey(),
		unixTime,
	))

	var response UserResponse
	resp, _, errs := u.client.Client().
		Get(fmt.Sprintf("%s/api/v1/auth/user", u.client.BaseURL())).
		Set(constants.Authorization, fmt.Sprintf("Bearer %s", token)).
		Set(constants.XServiceName, config2.Config.AppName).
		Set(constants.XApiKey, apiKey).
		Set(constants.XRequestAt, fmt.Sprintf("%d", unixTime)).
		Timeout(10 * time.Second).
		EndStruct(&response)
	if len(errs) > 0 {
		return nil, errs[0]
	}

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("user response: %s", response.Message)
	}

	return &response.Data, nil
}
