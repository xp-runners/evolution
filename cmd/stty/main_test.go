package main

import (
	"bytes"
	"testing"

	"github.com/xp-runners/evolution/internal/version"
)

func TestRun(t *testing.T) {
	const usage = "usage: stty size | --version\n"
	for _, tt := range []struct {
		name       string
		args       []string
		cols, rows int
		wantOut    string
		wantErr    string
		wantStatus int
	}{
		{name: "rows first", args: []string{"size"}, cols: 91, rows: 28, wantOut: "28 91\n"},
		{name: "no console", args: []string{"size"}, wantOut: "0 0\n"},
		{name: "version", args: []string{"--version"}, wantOut: "xp-runners " + version.Number + "\n"},
		{name: "missing", wantErr: usage, wantStatus: 1},
		{name: "unsupported", args: []string{"cols"}, wantErr: usage, wantStatus: 1},
		{name: "extra", args: []string{"size", "size"}, wantErr: usage, wantStatus: 1},
	} {
		t.Run(tt.name, func(t *testing.T) {
			var out, stderr bytes.Buffer
			status := run(tt.args, &out, &stderr, func() (int, int) { return tt.cols, tt.rows })
			if status != tt.wantStatus || out.String() != tt.wantOut || stderr.String() != tt.wantErr {
				t.Fatalf("got (%d, %q, %q); want (%d, %q, %q)", status, &out, &stderr, tt.wantStatus, tt.wantOut, tt.wantErr)
			}
		})
	}
}
