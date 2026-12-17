// SPDX-FileCopyrightText: Copyright 2026 The Minder Authors
// SPDX-License-Identifier: Apache-2.0

package cli

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestDiscoverOIDCConfig(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name        string
		handler     http.HandlerFunc
		useBadURL   bool
		wantTokenEP string
		wantErr     bool
	}{
		{
			name: "valid discovery document",
			handler: func(w http.ResponseWriter, r *http.Request) {
				if r.URL.Path != "/.well-known/openid-configuration" {
					http.NotFound(w, r)
					return
				}
				w.Header().Set("Content-Type", "application/json")
				_ = json.NewEncoder(w).Encode(map[string]any{
					"issuer":                 "http://" + r.Host,
					"token_endpoint":         "http://" + r.Host + "/oauth/token",
					"revocation_endpoint":    "http://" + r.Host + "/oauth/revoke",
					"end_session_endpoint":   "http://" + r.Host + "/oauth/logout",
					"authorization_endpoint": "http://" + r.Host + "/oauth/authorize",
					"jwks_uri":               "http://" + r.Host + "/oauth/jwks",
				})
			},
			wantTokenEP: "/oauth/token",
		},
		{
			name: "server returns 500",
			handler: func(w http.ResponseWriter, _ *http.Request) {
				http.Error(w, "internal error", http.StatusInternalServerError)
			},
			wantErr: true,
		},
		{
			name: "invalid JSON body",
			handler: func(w http.ResponseWriter, _ *http.Request) {
				w.Header().Set("Content-Type", "application/json")
				_, _ = w.Write([]byte("{not-json"))
			},
			wantErr: true,
		},
		{
			name:      "invalid issuer URL",
			useBadURL: true,
			wantErr:   true,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			issuerURL := "http://127.0.0.1:0"
			var client *http.Client
			if !tc.useBadURL {
				srv := httptest.NewServer(tc.handler)
				t.Cleanup(srv.Close)
				issuerURL = srv.URL
				client = srv.Client()
			}

			disc, err := DiscoverOIDCConfig(context.Background(), issuerURL, client)
			if tc.wantErr {
				require.Error(t, err)
				return
			}
			require.NoError(t, err)
			require.NotNil(t, disc)
			require.Contains(t, disc.TokenEndpoint, tc.wantTokenEP)
		})
	}
}

func TestRevokeToken(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name           string
		includeRevoke  bool
		wantErr        bool
		wantErrContain string
	}{
		{
			name:          "discovers revocation_endpoint and posts token",
			includeRevoke: true,
		},
		{
			name:           "missing revocation_endpoint returns error",
			includeRevoke:  false,
			wantErr:        true,
			wantErrContain: "revocation_endpoint",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			var revoked atomic.Bool
			var srv *httptest.Server
			srv = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				switch r.URL.Path {
				case "/realms/test-realm/.well-known/openid-configuration":
					w.Header().Set("Content-Type", "application/json")
					doc := map[string]any{
						"issuer":                 srv.URL + "/realms/test-realm",
						"token_endpoint":         srv.URL + "/realms/test-realm/token",
						"authorization_endpoint": srv.URL + "/realms/test-realm/auth",
						"jwks_uri":               srv.URL + "/realms/test-realm/jwks",
					}
					if tc.includeRevoke {
						doc["revocation_endpoint"] = srv.URL + "/custom/revoke"
					}
					_ = json.NewEncoder(w).Encode(doc)
				case "/custom/revoke":
					require.Equal(t, http.MethodPost, r.Method)
					revoked.Store(true)
					w.WriteHeader(http.StatusOK)
				default:
					http.NotFound(w, r)
				}
			}))
			t.Cleanup(srv.Close)

			err := RevokeToken("tok-123", srv.URL, "test-realm", "minder-cli", "refresh_token")
			if tc.wantErr {
				require.Error(t, err)
				require.Contains(t, err.Error(), tc.wantErrContain)
				require.False(t, revoked.Load())
				return
			}
			require.NoError(t, err)
			require.True(t, revoked.Load())
		})
	}
}
