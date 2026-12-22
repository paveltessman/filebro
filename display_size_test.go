package main

import "testing"

func TestDisplaySize(t *testing.T) {
	for size, want := range map[int64]string{
		0: "0", 159: "159", 582: "582", 1023: "1023",
		1024: "1.0K", 1025: "1.1K", 3072: "3.0K", 4096: "4.0K",
		10239: "10K", (1 << 20) - 1: "1.0M", 45 << 20: "45M",
		(1 << 63) - 1: "8.0E",
	} {
		if got := (entry{Size: size}).DisplaySize(); got != want {
			t.Errorf("DisplaySize(%d) = %q, want %q", size, got, want)
		}
	}
}
