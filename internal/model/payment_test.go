package model

import "testing"

func TestCanTransition(t *testing.T) {
	tests := []struct {
		name string
		from PaymentStatus
		to   PaymentStatus
		want bool
	}{
		{
			name: "pending to processing",
			from: Pending,
			to:   Processing,
			want: true,
		},
		{
			name: "pending to failed",
			from: Pending,
			to:   Failed,
			want: true,
		},
		{
			name: "processing to succeeded",
			from: Processing,
			to:   Succeeded,
			want: true,
		},
		{
			name: "processing to failed",
			from: Processing,
			to:   Failed,
			want: true,
		},
		{
			name: "pending to succeeded is invalid",
			from: Pending,
			to:   Succeeded,
			want: false,
		},
		{
			name: "succeeded to processing is invalid",
			from: Succeeded,
			to:   Processing,
			want: false,
		},
		{
			name: "failed to processing is invalid",
			from: Failed,
			to:   Processing,
			want: false,
		},
		{
			name: "pending to pending is invalid",
			from: Pending,
			to:   Pending,
			want: false,
		},
		{
			name: "processing to processing is invalid",
			from: Processing,
			to:   Processing,
			want: false,
		},
		{
			name: "succeeded to succeeded is invalid",
			from: Succeeded,
			to:   Succeeded,
			want: false,
		},
		{
			name: "failed to failed is invalid",
			from: Failed,
			to:   Failed,
			want: false,
		},
		{
			name: "unknown source status",
			from: PaymentStatus("UNKNOWN"),
			to:   Pending,
			want: false,
		},
		{
			name: "unknown destination status",
			from: Pending,
			to:   PaymentStatus("UNKNOWN"),
			want: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := CanTransition(tt.from, tt.to)

			if got != tt.want {
				t.Errorf(
					"CanTransition(%q, %q) = %v, want %v",
					tt.from,
					tt.to,
					got,
					tt.want,
				)
			}
		})
	}
}
