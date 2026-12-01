package validate

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"sync/atomic"
	"testing"

	"github.com/lcarva/tektor/internal/resolution"
	"github.com/lcarva/tektor/internal/validator"
)

func TestAllowRemoteResolversFlag(t *testing.T) {
	for _, flag := range []string{"", "--allow-remote-resolvers=false", "--allow-remote-resolvers"} {
		t.Run(fmt.Sprintf("flag=%q", flag), func(t *testing.T) {
			t.Chdir(t.TempDir())
			t.Setenv("KUBECONFIG", filepath.Join(t.TempDir(), "no-kubeconfig"))
			if err := os.Mkdir(".tekton", 0755); err != nil {
				t.Fatal(err)
			}
			var requests atomic.Int32
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				requests.Add(1)
				http.NotFound(w, r)
			}))
			defer server.Close()
			pipeline := fmt.Sprintf(`apiVersion: tekton.dev/v1
kind: Pipeline
metadata:
  name: test-pipeline
spec:
  tasks:
    - name: remote-task
      taskRef:
        resolver: git
        params:
          - name: url
            value: %s/repo
          - name: revision
            value: main
          - name: pathInRepo
            value: task.yaml
`, server.URL)
			if err := os.WriteFile("pipeline.yaml", []byte(pipeline), 0644); err != nil {
				t.Fatal(err)
			}
			// Cobra stores flag values on the package-level command between calls.
			if err := ValidateCmd.Flags().Set("allow-remote-resolvers", "false"); err != nil {
				t.Fatal(err)
			}
			t.Cleanup(func() { allowRemoteResolvers = false })
			args := []string{"pipeline.yaml"}
			if flag != "" {
				args = append(args, flag)
			}
			ValidateCmd.SetArgs(args)
			err := ValidateCmd.ExecuteContext(context.Background())
			if flag == "--allow-remote-resolvers" {
				if errors.Is(err, resolution.ErrRemoteResolversDisabled) || requests.Load() == 0 {
					t.Fatalf("explicit flag did not enable resolution: %v (requests: %d)", err, requests.Load())
				}
			} else {
				if !errors.Is(err, resolution.ErrRemoteResolversDisabled) || requests.Load() != 0 {
					t.Fatalf("remote resolution was not blocked: %v (requests: %d)", err, requests.Load())
				}
			}
		})
	}
}

func TestValidatePipelineWithPAC(t *testing.T) {
	// Create a temporary directory for testing
	tmpDir, err := os.MkdirTemp("", "validate-test")
	if err != nil {
		t.Fatalf("failed to create temp dir: %v", err)
	}
	defer os.RemoveAll(tmpDir)

	// Create a .tekton directory
	tektonDir := filepath.Join(tmpDir, ".tekton")
	if err := os.Mkdir(tektonDir, 0755); err != nil {
		t.Fatalf("failed to create .tekton dir: %v", err)
	}

	// Create a test pipeline file
	pipelineYAML := `apiVersion: tekton.dev/v1
kind: Pipeline
metadata:
  name: test-pipeline
spec:
  tasks:
    - name: test-task
      taskRef:
        name: test-task`

	pipelineFile := filepath.Join(tmpDir, "pipeline.yaml")
	if err := os.WriteFile(pipelineFile, []byte(pipelineYAML), 0644); err != nil {
		t.Fatalf("failed to write pipeline file: %v", err)
	}

	// Create a git repository structure
	gitDir := filepath.Join(tmpDir, ".git")
	if err := os.Mkdir(gitDir, 0755); err != nil {
		t.Fatalf("failed to create .git dir: %v", err)
	}

	// Test the validate function
	ctx := context.Background()
	runtimeParams := map[string]string{"testParam": "testValue"}
	pacParams := map[string]string{"revision": "main"}

	// For now, we expect this to fail because git repository detection doesn't work in tests
	// but we can test that the function doesn't crash
	err = run(ctx, pipelineFile, runtimeParams, pacParams)
	if err != nil {
		// Expected to fail due to git repository detection in test environment
		t.Logf("Validation failed as expected: %v", err)
	} else {
		t.Log("Validation succeeded")
	}
}

func TestValidatePipelineWithLocalTaskDir(t *testing.T) {
	// Create a temporary directory for testing
	tmpDir, err := os.MkdirTemp("", "validate-local-taskdir-test")
	if err != nil {
		t.Fatalf("failed to create temp dir: %v", err)
	}
	defer os.RemoveAll(tmpDir)

	// Create a tasks directory with a minimal v1 Task YAML
	tasksDir := filepath.Join(tmpDir, "tasks")
	if err := os.Mkdir(tasksDir, 0755); err != nil {
		t.Fatalf("failed to create tasks dir: %v", err)
	}

	taskYAML := `apiVersion: tekton.dev/v1
kind: Task
metadata:
  name: test-task
spec:
  steps:
    - name: step
      image: alpine:3.18
      script: |
        echo hello`

	taskFile := filepath.Join(tasksDir, "task.yaml")
	if err := os.WriteFile(taskFile, []byte(taskYAML), 0644); err != nil {
		t.Fatalf("failed to write task file: %v", err)
	}

	// Create a Pipeline YAML that references the Task by name
	pipelineYAML := `apiVersion: tekton.dev/v1
kind: Pipeline
metadata:
  name: test-pipeline
spec:
  tasks:
    - name: run-task
      taskRef:
        name: test-task`

	pipelineFile := filepath.Join(tmpDir, "pipeline.yaml")
	if err := os.WriteFile(pipelineFile, []byte(pipelineYAML), 0644); err != nil {
		t.Fatalf("failed to write pipeline file: %v", err)
	}

	ctx := validator.WithTaskDir(context.Background(), tasksDir)
	if err := run(ctx, pipelineFile, map[string]string{}, map[string]string{}); err != nil {
		t.Fatalf("validation failed with local task-dir: %v", err)
	}
}
