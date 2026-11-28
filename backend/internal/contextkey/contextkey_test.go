package contextkey

import (
	"testing"

	"github.com/forhumanz/smoll/backend/internal/contracts"
)

func intPtr(v int) *int { return &v }

func TestSedentaryBucketThresholds(t *testing.T) {
	tests := []struct {
		name    string
		minutes *int
		want    string
	}{
		{name: "absent", minutes: nil, want: contracts.Unknown},
		{name: "zero is short", minutes: intPtr(0), want: "short"},
		{name: "59 is short", minutes: intPtr(59), want: "short"},
		{name: "60 is medium", minutes: intPtr(60), want: "medium"},
		{name: "119 is medium", minutes: intPtr(119), want: "medium"},
		{name: "120 is long", minutes: intPtr(120), want: "long"},
		{name: "large value is long", minutes: intPtr(600), want: "long"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := SedentaryBucket(tt.minutes); got != tt.want {
				t.Errorf("SedentaryBucket() = %q, want %q", got, tt.want)
			}
		})
	}
}

func TestKeyFormat(t *testing.T) {
	tests := []struct {
		name string
		ctx  contracts.Context
		want string
	}{
		{
			name: "all signals known",
			ctx: contracts.Context{
				Location:         "office",
				TimeOfDay:        "afternoon",
				SedentaryMinutes: intPtr(150),
			},
			want: "office|afternoon|long",
		},
		{
			name: "absent sedentary minutes gives unknown bucket",
			ctx: contracts.Context{
				Location:         "home",
				TimeOfDay:        "morning",
				SedentaryMinutes: nil,
			},
			want: "home|morning|unknown",
		},
		{
			name: "unknown location and time",
			ctx: contracts.Context{
				Location:         contracts.Unknown,
				TimeOfDay:        contracts.Unknown,
				SedentaryMinutes: intPtr(30),
			},
			want: "unknown|unknown|short",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := Key(tt.ctx); got != tt.want {
				t.Errorf("Key() = %q, want %q", got, tt.want)
			}
		})
	}
}

func TestKeyIsStableForSameContext(t *testing.T) {
	ctx := contracts.Context{Location: "office", TimeOfDay: "afternoon", SedentaryMinutes: intPtr(90)}

	first := Key(ctx)
	for i := 0; i < 100; i++ {
		if got := Key(ctx); got != first {
			t.Fatalf("Key() changed between calls: %q then %q", first, got)
		}
	}
}
