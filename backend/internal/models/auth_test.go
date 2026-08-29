package models

import "testing"

func TestLoginRequestResolveUsername(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name    string
		request LoginRequest
		want    string
		valid   bool
	}{
		{name: "canonical username", request: LoginRequest{Username: " admin "}, want: "admin", valid: true},
		{name: "legacy identifier", request: LoginRequest{LoginIdentifier: " cashier "}, want: "cashier", valid: true},
		{name: "matching aliases", request: LoginRequest{Username: "admin", LoginIdentifier: "admin"}, want: "admin", valid: true},
		{name: "conflicting aliases", request: LoginRequest{Username: "admin", LoginIdentifier: "cashier"}, valid: false},
		{name: "missing username", request: LoginRequest{}, valid: false},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			username, valid := test.request.ResolveUsername()
			if username != test.want || valid != test.valid {
				t.Fatalf("ResolveUsername() = %q, %v; want %q, %v", username, valid, test.want, test.valid)
			}
		})
	}
}

func TestUserRoles(t *testing.T) {
	t.Parallel()

	if !UserRoleAdmin.IsPrivileged() || !UserRoleOwner.IsPrivileged() {
		t.Fatal("admin and legacy owner must be privileged")
	}
	if UserRoleCashier.IsPrivileged() {
		t.Fatal("cashier must not be privileged")
	}
	for _, role := range []UserRole{UserRoleAdmin, UserRoleOwner, UserRoleCashier} {
		if !role.IsValid() {
			t.Fatalf("expected role %q to be valid", role)
		}
	}
	if UserRole("root").IsValid() {
		t.Fatal("unknown role must be invalid")
	}
}
