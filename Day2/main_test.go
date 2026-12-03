package main

import "testing"

func TestTravelDistance(t *testing.T) {
	tests := []struct {
		program string
		want    int64
	}{
		{"obbvb", 16},
		{"roygbv", 11},
		{"vbgyor", 30},
		{"vvvvvv", 35},
	}

	for _, test := range tests {
		got, err := travelDistance([]byte(test.program))
		if err != nil {
			t.Fatalf("travelDistance(%q) returned an error: %v", test.program, err)
		}
		if got != test.want {
			t.Errorf("travelDistance(%q) = %d, want %d", test.program, got, test.want)
		}
	}
}

func TestRearrangedTravelDistance(t *testing.T) {
	tests := []struct {
		program string
		want    int64
	}{
		{"rybryb", 32},
		{"vrvbvg", 33},
		{"groovyyoyo", 55},
		{"roygbvroygbvroygbv", 103},
	}

	for _, test := range tests {
		got, err := rearrangedTravelDistance([]byte(test.program))
		if err != nil {
			t.Fatalf("rearrangedTravelDistance(%q) returned an error: %v", test.program, err)
		}
		if got != test.want {
			t.Errorf("rearrangedTravelDistance(%q) = %d, want %d", test.program, got, test.want)
		}
	}
}
