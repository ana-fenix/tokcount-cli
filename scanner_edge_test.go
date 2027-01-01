package main

import "testing"

func TestCountBytesEdgeCases(t *testing.T) {
	cases := []struct {
		name string
		in   string
		want Stats
	}{
		{"leading whitespace", "  alpha", Stats{Tokens: 1, Bytes: 7, Lines: 1}},
		{"mixed runs", "aa11!!", Stats{Tokens: 3, Bytes: 6, Lines: 1}},
		{"unicode bytes", string([]byte{0xC3, 0xA9}), Stats{Tokens: 1, Bytes: 2, Lines: 1}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := CountBytes([]byte(tc.in)); got != tc.want {
				t.Fatalf("CountBytes(%q) = %+v, want %+v", tc.in, got, tc.want)
			}
		})
	}
}
