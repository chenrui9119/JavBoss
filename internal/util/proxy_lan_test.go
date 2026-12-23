package util

import (
	"net/url"
	"testing"
)

func TestIsLANTarget(t *testing.T) {
	for _, tc := range []struct {
		raw  string
		want bool
	}{
		{"http://10.16.129.14:52743/v1", true},
		{"http://192.168.1.5:8080/x", true},
		{"http://172.16.0.9:9/x", true},
		{"http://127.0.0.1:8655/", true},
		{"http://localhost:1234/", true},
		{"http://[::1]:8655/", true},
		{"https://www.javbus.com/", false},
		{"https://8.8.8.8/x", false},
	} {
		u, err := url.Parse(tc.raw)
		if err != nil {
			t.Fatal(err)
		}
		if got := isLANTarget(u); got != tc.want {
			t.Errorf("%s: got %v want %v", tc.raw, got, tc.want)
		}
	}
}
