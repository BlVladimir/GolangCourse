package config

import (
	"strings"
	"testing"
	"time"
)

var allEnvKeys = []string{
	"MOVIE_BASE_URL", "DATABASE_URL", "REDIS_ADDR",
	"TIMEOUT", "HTTP_ADDR", "GRPC_ADDR", "WORKERS",
}

func clearEnv(t *testing.T) {
	t.Helper()
	for _, k := range allEnvKeys {
		t.Setenv(k, "")
	}
}

func TestLoadConfig(t *testing.T) {
	tests := []struct {
		name    string
		env     map[string]string
		want    Config
		wantErr string
	}{
		{
			name: "defaults",
			env:  nil,
			want: Config{
				MovieBaseURL: defaultMovieBaseURL,
				DatabaseURL:  defaultDatabaseURL,
				RedisAddr:    defaultRedisAddr,
				Timeout:      defaultTimeout,
				HTTPAddr:     defaultHTTPAddr,
				GRPCAddr:     defaultGRPCAddr,
				WorkersCount: defaultWorkersCount,
			},
		},
		{
			name: "all overrides",
			env: map[string]string{
				"MOVIE_BASE_URL": "http://localhost:8000",
				"DATABASE_URL":   "postgres://user:pass@db:5432/movies",
				"REDIS_ADDR":     "redis-custom:6380",
				"TIMEOUT":        "10s",
				"HTTP_ADDR":      ":9000",
				"GRPC_ADDR":      ":9001",
				"WORKERS":        "5",
			},
			want: Config{
				MovieBaseURL: "http://localhost:8000",
				DatabaseURL:  "postgres://user:pass@db:5432/movies",
				RedisAddr:    "redis-custom:6380",
				Timeout:      10 * time.Second,
				HTTPAddr:     ":9000",
				GRPCAddr:     ":9001",
				WorkersCount: 5,
			},
		},
		{
			name: "partial overrides",
			env: map[string]string{
				"MOVIE_BASE_URL": "http://custom",
				"WORKERS":        "7",
			},
			want: Config{
				MovieBaseURL: "http://custom",
				DatabaseURL:  defaultDatabaseURL,
				RedisAddr:    defaultRedisAddr,
				Timeout:      defaultTimeout,
				HTTPAddr:     defaultHTTPAddr,
				GRPCAddr:     defaultGRPCAddr,
				WorkersCount: 7,
			},
		},
		{
			name:    "invalid TIMEOUT format",
			env:     map[string]string{"TIMEOUT": "notaduration"},
			wantErr: "TIMEOUT: expected duration",
		},
		{
			name:    "invalid WORKERS format",
			env:     map[string]string{"WORKERS": "abc"},
			wantErr: "WORKERS: expected integer",
		},
		{
			name:    "zero TIMEOUT",
			env:     map[string]string{"TIMEOUT": "0s"},
			wantErr: "TIMEOUT must be > 0",
		},
		{
			name:    "negative TIMEOUT",
			env:     map[string]string{"TIMEOUT": "-1s"},
			wantErr: "TIMEOUT must be > 0",
		},
		{
			name:    "zero WORKERS",
			env:     map[string]string{"WORKERS": "0"},
			wantErr: "WORKERS must be > 0",
		},
		{
			name:    "negative WORKERS",
			env:     map[string]string{"WORKERS": "-5"},
			wantErr: "WORKERS must be > 0",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			clearEnv(t)
			for k, v := range tt.env {
				t.Setenv(k, v)
			}

			got, err := LoadConfig()

			if tt.wantErr != "" {
				if err == nil {
					t.Fatalf("expected error containing %q, got nil", tt.wantErr)
				}
				if !strings.Contains(err.Error(), tt.wantErr) {
					t.Fatalf("error %q does not contain %q", err.Error(), tt.wantErr)
				}
				return
			}

			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if got != tt.want {
				t.Errorf("Config mismatch\n  got:  %+v\n  want: %+v", got, tt.want)
			}
		})
	}
}
