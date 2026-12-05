package grpc_api

import (
	"context"
	"errors"
	"testing"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	"github.com/BlVladimir/GolangCourse/internal/domain"
)

func TestMapError(t *testing.T) {
	tests := []struct {
		name     string
		err      error
		wantCode codes.Code
	}{
		{"invalid range", domain.ErrInvalidRange, codes.InvalidArgument},
		{"wrapped invalid range", errors.Join(domain.ErrInvalidRange, errors.New("x")), codes.InvalidArgument},
		{"not found", domain.ErrNotFound, codes.NotFound},
		{"upstream", domain.ErrUpstream, codes.Unavailable},
		{"context canceled", context.Canceled, codes.Canceled},
		{"deadline exceeded", context.DeadlineExceeded, codes.DeadlineExceeded},
		{"unknown", errors.New("boom"), codes.Internal},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := mapError(tt.err)
			st, ok := status.FromError(got)
			if !ok {
				t.Fatalf("not a status error: %v", got)
			}
			if st.Code() != tt.wantCode {
				t.Errorf("code: got %v, want %v", st.Code(), tt.wantCode)
			}
		})
	}
}
