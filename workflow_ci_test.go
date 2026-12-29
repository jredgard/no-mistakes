package main

import (
	"slices"
	"testing"
)

func TestCIWorkflowRunsTestsOnAllSupportedDesktopPlatforms(t *testing.T) {
	job := ciTestJob(t)
	got := make(map[string]int)
	for _, row := range job.Strategy.Matrix.Include {
		got[row["os"]]++
	}

	want := map[string]int{
		"ubuntu-latest":  1,
		"macos-latest":   1,
		"windows-latest": 12,
	}
	if len(got) != len(want) {
		t.Fatalf("test matrix operating systems = %v, want %v", got, want)
	}
	for osName, count := range want {
		if got[osName] != count {
			t.Errorf("test matrix rows for %q = %d, want %d", osName, got[osName], count)
		}
	}
}

func TestCIWorkflowUsesRaceTestsOnUnixRunners(t *testing.T) {
	job := ciTestJob(t)
	for _, runner := range []struct{ os, timeout string }{
		{"Linux", "15m"},
		{"macOS", "25m"},
	} {
		commands := workflowCommandsMatching(job.Steps, func(step wfStep) bool {
			return exactRunnerOSCondition(step.If, "==", runner.os)
		})
		want := []string{"test", "-race", "-timeout=" + runner.timeout, "./..."}
		matches := 0
		for _, command := range commands {
			if command.name == "go" && slices.Equal(command.args, want) {
				matches++
			}
		}
		if matches != 1 {
			t.Errorf("%s must run go %v exactly once; normalized commands: %#v", runner.os, want, commands)
		}
	}
}
