package main

import (
	"bytes"
	"context"
	"runtime"
	"runtime/debug"
	"strings"
	"testing"

	"github.com/raven-clown/airlock/internal/config"
)

func TestRun(t *testing.T) {
	tests := []struct {
		name       string
		args       []string
		wantCode   int
		wantStdout string
		wantStderr string
	}{
		{name: "version", args: []string{"version"}, wantCode: 0, wantStdout: "airlock dev\n"},
		{name: "no command", args: nil, wantCode: 2, wantStderr: "usage: airlock <command>"},
		{name: "unknown command", args: []string{"nope"}, wantCode: 2, wantStderr: `unknown command "nope"`},
		{name: "help", args: []string{"help"}, wantCode: 0, wantStdout: "serve"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var stdout, stderr bytes.Buffer
			code := run(context.Background(), tt.args, strings.NewReader(""), &stdout, &stderr, config.Env{})
			if code != tt.wantCode {
				t.Errorf("exit code = %d, want %d", code, tt.wantCode)
			}
			if !strings.Contains(stdout.String(), tt.wantStdout) {
				t.Errorf("stdout = %q, want it to contain %q", stdout.String(), tt.wantStdout)
			}
			if !strings.Contains(stderr.String(), tt.wantStderr) {
				t.Errorf("stderr = %q, want it to contain %q", stderr.String(), tt.wantStderr)
			}
		})
	}
}

func TestVersion(t *testing.T) {
	goLine := "go: " + runtime.Version() + "\n"
	tests := []struct {
		name string
		info *debug.BuildInfo
		ok   bool
		want string
	}{
		{
			name: "full info",
			info: &debug.BuildInfo{Settings: []debug.BuildSetting{
				{Key: "vcs", Value: "git"},
				{Key: "vcs.revision", Value: "958fded3a1b2c4d5e6f708192a3b4c5d6e7f8091"},
				{Key: "vcs.modified", Value: "true"},
			}},
			ok:   true,
			want: "airlock dev\ncommit: 958fded (modified)\n" + goLine,
		},
		{
			name: "clean tree",
			info: &debug.BuildInfo{Settings: []debug.BuildSetting{
				{Key: "vcs.revision", Value: "958fded3a1b2c4d5e6f708192a3b4c5d6e7f8091"},
				{Key: "vcs.modified", Value: "false"},
			}},
			ok:   true,
			want: "airlock dev\ncommit: 958fded\n" + goLine,
		},
		{
			name: "short revision",
			info: &debug.BuildInfo{Settings: []debug.BuildSetting{{Key: "vcs.revision", Value: "abc"}}},
			ok:   true,
			want: "airlock dev\ncommit: abc\n" + goLine,
		},
		{
			name: "no vcs settings",
			info: &debug.BuildInfo{Settings: []debug.BuildSetting{{Key: "-trimpath", Value: "true"}}},
			ok:   true,
			want: "airlock dev\n" + goLine,
		},
		{
			name: "no build info",
			ok:   false,
			want: "airlock dev\n" + goLine,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			old := readBuildInfo
			t.Cleanup(func() { readBuildInfo = old })
			readBuildInfo = func() (*debug.BuildInfo, bool) { return tt.info, tt.ok }
			var stdout, stderr bytes.Buffer
			if code := run(context.Background(), []string{"version"}, strings.NewReader(""), &stdout, &stderr, config.Env{}); code != 0 {
				t.Fatalf("exit code = %d, stderr %q", code, stderr.String())
			}
			if stdout.String() != tt.want {
				t.Errorf("stdout = %q, want %q", stdout.String(), tt.want)
			}
		})
	}
}
