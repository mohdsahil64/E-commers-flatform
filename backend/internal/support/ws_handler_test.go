package support

import (
	"testing"
	"time"

	"github.com/zolido/backend/internal/auth"
)

func TestParseWSAccessToken(t *testing.T) {
	manager := auth.NewManager("access-secret", "refresh-secret", 15*time.Minute, 24*time.Hour)
	validToken, _, err := manager.IssueAccess("customer-1", "customer", "", nil, nil)
	if err != nil {
		t.Fatalf("issue valid token: %v", err)
	}

	expiredManager := auth.NewManager("access-secret", "refresh-secret", -time.Minute, 24*time.Hour)
	expiredToken, _, err := expiredManager.IssueAccess("customer-1", "customer", "", nil, nil)
	if err != nil {
		t.Fatalf("issue expired token: %v", err)
	}

	tests := []struct {
		name          string
		authorization string
		queryToken    string
		wantErr       bool
		wantUserID    string
	}{
		{
			name:          "valid bearer JWT",
			authorization: "Bearer " + validToken,
			wantUserID:    "customer-1",
		},
		{
			name:       "legacy query token fallback",
			queryToken: validToken,
			wantUserID: "customer-1",
		},
		{
			name:          "invalid bearer JWT",
			authorization: "Bearer not-a-jwt",
			wantErr:       true,
		},
		{
			name:          "expired bearer JWT",
			authorization: "Bearer " + expiredToken,
			wantErr:       true,
		},
		{
			name:    "missing token",
			wantErr: true,
		},
		{
			name:          "malformed bearer header",
			authorization: "Basic " + validToken,
			queryToken:    validToken,
			wantErr:       true,
		},
		{
			name:          "invalid bearer does not fall back to valid query token",
			authorization: "Bearer not-a-jwt",
			queryToken:    validToken,
			wantErr:       true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			claims, err := parseWSAccessToken(manager, tt.authorization, tt.queryToken)
			if tt.wantErr {
				if err == nil {
					t.Fatal("expected token validation error")
				}
				return
			}
			if err != nil {
				t.Fatalf("parse token: %v", err)
			}
			if claims.UserID != tt.wantUserID {
				t.Fatalf("user ID = %q, want %q", claims.UserID, tt.wantUserID)
			}
		})
	}
}
