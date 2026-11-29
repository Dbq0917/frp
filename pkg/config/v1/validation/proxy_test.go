// Copyright 2026 The frp Authors
//
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//     http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.

package validation

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/require"

	v1 "github.com/fatedier/frp/pkg/config/v1"
)

func TestValidateProxyBaseHealthCheck(t *testing.T) {
	caFile := filepath.Join(t.TempDir(), "ca.pem")
	require.NoError(t, os.WriteFile(caFile, []byte("ca"), 0o600))

	tests := []struct {
		name    string
		health  v1.HealthCheckConfig
		wantErr string
	}{
		{
			name:   "tcp without path",
			health: v1.HealthCheckConfig{Type: "tcp"},
		},
		{
			name:    "http requires path",
			health:  v1.HealthCheckConfig{Type: "http"},
			wantErr: "health check path should not be empty",
		},
		{
			name:   "http with path",
			health: v1.HealthCheckConfig{Type: "http", Path: "/health"},
		},
		{
			name:    "https requires path",
			health:  v1.HealthCheckConfig{Type: "https"},
			wantErr: "health check path should not be empty",
		},
		{
			name:   "https with path",
			health: v1.HealthCheckConfig{Type: "https", Path: "/health"},
		},
		{
			name:   "https with readable CA file",
			health: v1.HealthCheckConfig{Type: "https", Path: "/health", TLSCaFile: caFile},
		},
		{
			name:    "https with missing CA file",
			health:  v1.HealthCheckConfig{Type: "https", Path: "/health", TLSCaFile: filepath.Join(t.TempDir(), "missing.pem")},
			wantErr: "health check tlsCaFile is invalid",
		},
		{
			name:    "unsupported type",
			health:  v1.HealthCheckConfig{Type: "grpc"},
			wantErr: "not support health check type: grpc",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			cfg := &v1.ProxyBaseConfig{
				Name: "test",
				Transport: v1.ProxyTransport{
					BandwidthLimitMode: "client",
				},
				ProxyBackend: v1.ProxyBackend{
					LocalPort: 8080,
				},
				HealthCheck: tt.health,
			}
			err := validateProxyBaseConfigForClient(cfg)
			if tt.wantErr == "" {
				require.NoError(t, err)
				return
			}
			require.ErrorContains(t, err, tt.wantErr)
		})
	}
}

func TestValidateDomainConfigForServerRejectsSubdomainHostCaseInsensitively(t *testing.T) {
	tests := []struct {
		name          string
		subDomainHost string
		customDomain  string
		wantErr       bool
	}{
		{
			name:          "lowercase subdomain",
			subDomainHost: "frp.example.com",
			customDomain:  "victim.frp.example.com",
			wantErr:       true,
		},
		{
			name:          "mixed case custom domain",
			subDomainHost: "frp.example.com",
			customDomain:  "victim.FRP.example.com",
			wantErr:       true,
		},
		{
			name:          "mixed case wildcard domain",
			subDomainHost: "frp.example.com",
			customDomain:  "*.FRP.example.com",
			wantErr:       true,
		},
		{
			name:          "mixed case subdomain host",
			subDomainHost: "FRP.Example.Com",
			customDomain:  "victim.frp.example.com",
			wantErr:       true,
		},
		{
			name:          "external domain",
			subDomainHost: "frp.example.com",
			customDomain:  "victim.example.net",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := validateDomainConfigForServer(
				&v1.DomainConfig{CustomDomains: []string{tt.customDomain}},
				&v1.ServerConfig{SubDomainHost: tt.subDomainHost},
			)
			if tt.wantErr {
				require.ErrorContains(t, err, "should not belong to subdomain host")
				return
			}
			require.NoError(t, err)
		})
	}
}

func TestValidateAnnotationsQualifiedName(t *testing.T) {
	require.NoError(t, ValidateAnnotations(map[string]string{
		"frp.e2e.test/foo":       "value1",
		"app.kubernetes.io/name": "value2",
	}))
	// The call site lowercases keys before validation.
	require.NoError(t, ValidateAnnotations(map[string]string{"Example.COM/MyName": "value"}))

	err := ValidateAnnotations(map[string]string{"bad key": "value"})
	require.ErrorContains(t, err, "annotation key bad key is invalid: name part must consist of alphanumeric characters")

	err = ValidateAnnotations(map[string]string{"example.com/": "value"})
	require.ErrorContains(t, err, "name part must be non-empty")
}
