package provider

import "testing"

func TestIntervalToSeconds(t *testing.T) {
	tests := []struct {
		input    string
		expected int
		wantErr  bool
	}{
		{"1m", 60, false},
		{"5m", 300, false},
		{"1h", 3600, false},
		{"1d", 86400, false},
		{"1w", 604800, false},
		{"invalid", 0, true},
		{"", 0, true},
		{"2d", 0, true},
	}
	for _, tt := range tests {
		t.Run(tt.input, func(t *testing.T) {
			got, err := IntervalToSeconds(tt.input)
			if (err != nil) != tt.wantErr {
				t.Errorf("IntervalToSeconds(%q) error = %v, wantErr %v", tt.input, err, tt.wantErr)
				return
			}
			if got != tt.expected {
				t.Errorf("IntervalToSeconds(%q) = %d, want %d", tt.input, got, tt.expected)
			}
		})
	}
}

func TestSecondsToInterval(t *testing.T) {
	tests := []struct {
		input    int
		expected string
		wantErr  bool
	}{
		{60, "1m", false},
		{300, "5m", false},
		{3600, "1h", false},
		{86400, "1d", false},
		{604800, "1w", false},
		{99, "", true},
		{0, "", true},
	}
	for _, tt := range tests {
		t.Run(tt.expected, func(t *testing.T) {
			got, err := SecondsToInterval(tt.input)
			if (err != nil) != tt.wantErr {
				t.Errorf("SecondsToInterval(%d) error = %v, wantErr %v", tt.input, err, tt.wantErr)
				return
			}
			if got != tt.expected {
				t.Errorf("SecondsToInterval(%d) = %q, want %q", tt.input, got, tt.expected)
			}
		})
	}
}
