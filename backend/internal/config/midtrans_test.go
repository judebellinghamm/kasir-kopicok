package config

import (
	"testing"

	"github.com/midtrans/midtrans-go"
)

func TestLoadMidtransConfig(t *testing.T) {
	t.Setenv("MIDTRANS_SERVER_KEY", "SB-Mid-server-test")
	t.Setenv("MIDTRANS_ENVIRONMENT", "production")
	config, err := LoadMidtransConfig()
	if err != nil {
		t.Fatalf("LoadMidtransConfig() error = %v", err)
	}
	if config.ServerKey != "SB-Mid-server-test" || config.Environment != midtrans.Production {
		t.Fatalf("unexpected Midtrans config: %+v", config)
	}
}

func TestLoadMidtransConfigRejectsMissingOrInvalidValues(t *testing.T) {
	t.Setenv("MIDTRANS_SERVER_KEY", "")
	if _, err := LoadMidtransConfig(); err == nil {
		t.Fatal("missing server key should fail")
	}
	t.Setenv("MIDTRANS_SERVER_KEY", "SB-Mid-server-test")
	t.Setenv("MIDTRANS_ENVIRONMENT", "staging")
	if _, err := LoadMidtransConfig(); err == nil {
		t.Fatal("invalid environment should fail")
	}
}

func TestMidtransEnvironmentName(t *testing.T) {
	tests := []struct {
		environment midtrans.EnvironmentType
		want        string
	}{
		{environment: midtrans.Sandbox, want: "sandbox"},
		{environment: midtrans.Production, want: "production"},
		{environment: midtrans.EnvironmentType(99), want: "unknown"},
	}
	for _, test := range tests {
		if got := MidtransEnvironmentName(test.environment); got != test.want {
			t.Fatalf("MidtransEnvironmentName(%d) = %q; want %q", test.environment, got, test.want)
		}
	}
}
