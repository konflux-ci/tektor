package validator

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"

	v1 "github.com/tektoncd/pipeline/pkg/apis/pipeline/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"

	"github.com/lcarva/tektor/internal/resolution"
)

func remoteTask(resolver, endpoint string) v1.PipelineTask {
	params := v1.Params{
		{Name: "url", Value: *v1.NewStructuredValues(endpoint + "/repo")},
		{Name: "revision", Value: *v1.NewStructuredValues("main")},
		{Name: "pathInRepo", Value: *v1.NewStructuredValues("task.yaml")},
	}
	if resolver == "bundles" {
		params = v1.Params{
			{Name: "bundle", Value: *v1.NewStructuredValues(strings.TrimPrefix(endpoint, "http://") + "/tasks:latest")},
			{Name: "name", Value: *v1.NewStructuredValues("test-task")},
			{Name: "kind", Value: *v1.NewStructuredValues("task")},
		}
	}
	return v1.PipelineTask{
		Name: "test-task",
		TaskRef: &v1.TaskRef{ResolverRef: v1.ResolverRef{
			Resolver: v1.ResolverName(resolver),
			Params:   params,
		}},
	}
}

func TestRemoteResolverOptIn(t *testing.T) {
	// No test makes requests to a public registry or git host. The opt-in cases
	// intentionally reach a local server which returns a terminal resolver error.
	for _, resolver := range []string{"git", "bundles"} {
		for _, allow := range []bool{false, true} {
			name := resolver + "/disabled"
			if allow {
				name = resolver + "/enabled"
			}
			t.Run(name, func(t *testing.T) {
				var requests atomic.Int32
				server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
					requests.Add(1)
					http.NotFound(w, r)
				}))
				defer server.Close()
				t.Setenv("DOCKER_CONFIG", t.TempDir())

				ctx := context.Background()
				if allow {
					ctx = resolution.WithRemoteResolvers(ctx)
				}
				_, err := taskSpecFromPipelineTask(ctx, remoteTask(resolver, server.URL), nil)
				if allow {
					if errors.Is(err, resolution.ErrRemoteResolversDisabled) {
						t.Fatalf("explicit opt-in was ignored: %v", err)
					}
					if requests.Load() == 0 {
						t.Fatalf("opted-in resolver did not contact test server: %v", err)
					}
				} else {
					if !errors.Is(err, resolution.ErrRemoteResolversDisabled) {
						t.Errorf("expected disabled resolver error, got %v", err)
					}
					if requests.Load() != 0 {
						t.Errorf("disabled resolver made %d requests", requests.Load())
					}
				}
			})
		}
	}
}

func TestRemoteResolversDisabledInPipelineAndPipelineRun(t *testing.T) {
	for _, resolver := range []string{"git", "bundles"} {
		for _, finally := range []bool{false, true} {
			p := v1.Pipeline{
				ObjectMeta: metav1.ObjectMeta{Name: "test-pipeline"},
				Spec:       v1.PipelineSpec{Tasks: []v1.PipelineTask{remoteTask(resolver, "http://127.0.0.1:1")}},
			}
			name := resolver + "/tasks"
			if finally {
				name = resolver + "/finally"
				p.Spec.Finally = p.Spec.Tasks
				p.Spec.Tasks = []v1.PipelineTask{{
					Name:     "embedded-task",
					TaskSpec: &v1.EmbeddedTask{TaskSpec: v1.TaskSpec{Steps: []v1.Step{{Name: "step", Image: "alpine"}}}},
				}}
			}
			t.Run(name, func(t *testing.T) {
				if err := ValidatePipeline(context.Background(), p, nil); !errors.Is(err, resolution.ErrRemoteResolversDisabled) {
					t.Errorf("Pipeline: expected disabled resolver error, got %v", err)
				}
				pr := v1.PipelineRun{
					ObjectMeta: metav1.ObjectMeta{Name: "test-run"},
					Spec:       v1.PipelineRunSpec{PipelineSpec: &p.Spec},
				}
				if err := ValidatePipelineRun(context.Background(), pr); !errors.Is(err, resolution.ErrRemoteResolversDisabled) {
					t.Errorf("PipelineRun: expected disabled resolver error, got %v", err)
				}
			})
		}
	}
}
