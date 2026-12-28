package main

import "testing"

func TestStatusLine(t *testing.T) {
	for _, arch := range []string{"amd64", "arm64"} {
		t.Run(arch, func(t *testing.T) {
			got := statusLine("linux", arch)
			want := "standcheck: ready (linux/" + arch + ")"
			if got != want {
				t.Fatalf("statusLine() = %q, want %q", got, want)
			}
		})
	}
}
