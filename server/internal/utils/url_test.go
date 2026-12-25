package utils

import "testing"

func TestIsLocalURL(t *testing.T) {
	tests := []struct {
		url  string
		want bool
	}{
		{url: "http://localhost:8081", want: true},
		{url: "http://127.0.0.1:8081", want: true},
		{url: "http://[::1]:8081", want: true},
		{url: "http://169.254.169.254/latest/meta-data", want: false},
		{url: "http://localhost.evil.com:8081", want: false},
		{url: "http://10.0.0.5:8081", want: false},
		{url: "", want: false},
		{url: "://bad", want: false},
	}

	for _, tc := range tests {
		t.Run(tc.url, func(t *testing.T) {
			if got := IsLocalURL(tc.url); got != tc.want {
				t.Errorf("IsLocalURL(%q) = %v, want %v", tc.url, got, tc.want)
			}
		})
	}
}
