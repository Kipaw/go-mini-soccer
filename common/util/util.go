package util

import (
	"fmt"
	"os"
	"strconv"
	"strings"

	"github.com/sirupsen/logrus"
	"github.com/spf13/viper"
)

func BindFromJSON(dest any, filename, path string) error {
	v := viper.New()

	v.SetConfigType("json")
	v.AddConfigPath(path)
	v.SetConfigName(filename)

	err := v.ReadInConfig()
	if err != nil {
		return err
	}

	err = v.Unmarshal(&dest)
	if err != nil {
		logrus.Errorf("failed to unmarshal: %v", err)
		return err
	}

	return nil
}

func SetEnvFromConsulKV(v *viper.Viper) error {
	for _, key := range v.AllKeys() {
		var val string

		switch value := v.Get(key).(type) {
		case string:
			val = value
		case bool:
			val = strconv.FormatBool(value)
		case float64: // angka dari JSON selalu float64
			val = strconv.FormatFloat(value, 'f', -1, 64)
		default:
			logrus.Warnf("skip env %s: unsupported type %T", key, value)
			continue
		}

		envKey := strings.ToUpper(strings.ReplaceAll(key, ".", "_"))
		if err := os.Setenv(envKey, val); err != nil {
			return fmt.Errorf("failed to set env %s: %w", envKey, err)
		}
	}

	return nil
}
func BindFromConsul(dest any, endPoint, path string) error {
	v := viper.New()
	v.SetConfigType("json")
	err := v.AddRemoteProvider("consul", endPoint, path)
	if err != nil {
		logrus.Errorf("failed to add remote provider: %v", err)
		return err
	}

	err = v.ReadRemoteConfig()
	if err != nil {
		logrus.Errorf("failed to read remote config: %v", err)
		return err
	}

	err = v.Unmarshal(&dest)
	if err != nil {
		logrus.Errorf("failed to unmarshal: %v", err)
		return err
	}

	err = SetEnvFromConsulKV(v)
	if err != nil {
		logrus.Errorf("failed to set env from consul kv: %v", err)
		return err
	}

	return nil
}
