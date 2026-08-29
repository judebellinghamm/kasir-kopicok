package config

import (
	"errors"
	"os"
	"strings"

	"github.com/midtrans/midtrans-go"
)

const placeholderMidtransServerKey = "replace-with-midtrans-server-key"

type MidtransConfig struct {
	ServerKey   string
	Environment midtrans.EnvironmentType
}

func MidtransEnvironmentName(environment midtrans.EnvironmentType) string {
	switch environment {
	case midtrans.Sandbox:
		return "sandbox"
	case midtrans.Production:
		return "production"
	default:
		return "unknown"
	}
}

func LoadMidtransConfig() (MidtransConfig, error) {
	serverKey := strings.TrimSpace(os.Getenv("MIDTRANS_SERVER_KEY"))
	if serverKey == "" || serverKey == placeholderMidtransServerKey {
		return MidtransConfig{}, errors.New("MIDTRANS_SERVER_KEY is required")
	}

	environment := midtrans.Sandbox
	switch strings.ToLower(strings.TrimSpace(os.Getenv("MIDTRANS_ENVIRONMENT"))) {
	case "", "sandbox":
	case "production":
		environment = midtrans.Production
	default:
		return MidtransConfig{}, errors.New("MIDTRANS_ENVIRONMENT must be sandbox or production")
	}

	return MidtransConfig{ServerKey: serverKey, Environment: environment}, nil
}
