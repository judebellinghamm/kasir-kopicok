package middleware

import "testing"

func TestWebSocketBearerToken(t *testing.T) {
	tests := []struct {
		name   string
		header string
		want   string
		ok     bool
	}{
		{name: "valid", header: WebSocketAuthProtocol + ", jwt.token.value", want: "jwt.token.value", ok: true},
		{name: "case insensitive marker", header: "KOPICOK-AUTH, token", want: "token", ok: true},
		{name: "missing marker", header: "token", ok: false},
		{name: "missing token", header: WebSocketAuthProtocol, ok: false},
		{name: "empty token", header: WebSocketAuthProtocol + ",  ", ok: false},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			got, ok := webSocketBearerToken(test.header)
			if got != test.want || ok != test.ok {
				t.Fatalf("webSocketBearerToken(%q) = %q, %v; want %q, %v", test.header, got, ok, test.want, test.ok)
			}
		})
	}
}
