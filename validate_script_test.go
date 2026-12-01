package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"testing"

	"sigs.k8s.io/yaml"
)

func TestActionRemoteResolversOptIn(t *testing.T) {
	script, err := filepath.Abs("validate.sh")
	if err != nil {
		t.Fatal(err)
	}
	for _, value := range []string{"", "false", "true", "TRUE", "invalid"} {
		t.Run("input="+value, func(t *testing.T) {
			dir := t.TempDir()
			build := filepath.Join(dir, "build")
			if err := os.Mkdir(build, 0755); err != nil {
				t.Fatal(err)
			}
			// Capture the exact argv passed by the Action wrapper, without network.
			binary := "#!/bin/bash\nprintf '%s\\n' \"$@\" > \"$TEKTOR_TEST_ARGS\"\n"
			if err := os.WriteFile(filepath.Join(build, "tektor"), []byte(binary), 0755); err != nil {
				t.Fatal(err)
			}
			argsFile := filepath.Join(dir, "args")
			for key, val := range map[string]string{
				"GITHUB_ACTION_PATH":            dir,
				"CHANGED_FILES":                 "pipeline.yaml",
				"FAIL_ON_ERROR":                 "true",
				"VERBOSE":                       "false",
				"GITHUB_OUTPUT":                 "",
				"TEKTOR_PARAMS":                 "",
				"TEKTOR_PAC_PARAMS":             "",
				"TEKTOR_TASK_DIR":               "",
				"TEKTOR_ALLOW_REMOTE_RESOLVERS": value,
				"TEKTOR_TEST_ARGS":              argsFile,
			} {
				t.Setenv(key, val)
			}
			if output, err := exec.Command("bash", script).CombinedOutput(); err != nil {
				t.Fatalf("validate.sh failed: %v\n%s", err, output)
			}
			args, err := os.ReadFile(argsFile)
			if err != nil {
				t.Fatal(err)
			}
			want := "validate\npipeline.yaml\n"
			if value == "true" {
				want = "validate\n--allow-remote-resolvers\npipeline.yaml\n"
			}
			if string(args) != want {
				t.Errorf("argv = %q, want %q", args, want)
			}
		})
	}
}

func TestActionRemoteResolversInputDefault(t *testing.T) {
	// Check the composite-action metadata as well as the shell wrapper above.
	data, err := os.ReadFile("action.yml")
	if err != nil {
		t.Fatal(err)
	}
	var action struct {
		Inputs map[string]struct{ Default string }
		Runs   struct {
			Steps []struct{ Env map[string]string }
		}
	}
	if err := yaml.Unmarshal(data, &action); err != nil {
		t.Fatal(err)
	}
	if action.Inputs["allow-remote-resolvers"].Default != "false" {
		t.Error("Action must disable remote resolvers by default")
	}
	for _, step := range action.Runs.Steps {
		if step.Env["TEKTOR_ALLOW_REMOTE_RESOLVERS"] == "${{ inputs.allow-remote-resolvers }}" {
			return
		}
	}
	t.Error("Action does not pass the remote-resolvers input to validate.sh")
}
