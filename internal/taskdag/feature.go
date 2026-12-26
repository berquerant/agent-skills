package taskdag

import (
	"context"
	"path/filepath"
	"slices"

	"github.com/berquerant/agent-skills/internal/feature"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

const featureName = "task-dag"

var toolNames = []string{
	"dag_create",
	"dag_next",
	"dag_transition",
	"dag_status",
	"dag_render",
	"dag_list",
	"dag_delete",
}

// Feature registers the task-dag MCP tools.
type Feature struct {
	stateDir string
	storage  *Storage
	clock    feature.Clock
}

// NewFeature creates a task-dag Feature.
func NewFeature() *Feature {
	return &Feature{}
}

// NewFeatureWithDir creates a task-dag Feature with a custom state directory.
func NewFeatureWithDir(stateDir string) *Feature {
	return &Feature{stateDir: stateDir}
}

// Name returns the canonical feature name ("task-dag").
func (f *Feature) Name() string {
	return featureName
}

// Tools returns the registered tool names for task-dag.
func (f *Feature) Tools() []string {
	return slices.Clone(toolNames)
}

// Register initializes storage and adds the 7 task-dag tools to the MCP server.
func (f *Feature) Register(s *mcp.Server, env feature.Env) error {
	baseDir := f.stateDir
	if baseDir == "" {
		baseDir = filepath.Join(env.StateDir, featureName)
	}
	st, err := NewStorage(baseDir)
	if err != nil {
		return err
	}
	f.storage = st
	f.clock = env.EffectiveClock()

	f.registerCreateAndNext(s, env)
	f.registerTransitionAndStatus(s, env)
	f.registerRenderListDelete(s, env)
	return nil
}

func (f *Feature) registerCreateAndNext(s *mcp.Server, env feature.Env) {
	feature.AddSafeTool(
		s,
		env,
		&mcp.Tool{
			Name:        "dag_create",
			Description: "Validate and create a Directed Acyclic Graph (DAG) of tasks with explicit dependencies, resource scopes, and wait profiles.",
			Annotations: feature.WriteAnnotations(false),
		},
		func(_ context.Context, _ *mcp.CallToolRequest, in CreateInput) (CreateOutput, error) {
			return f.handleCreate(in)
		},
	)

	feature.AddSafeTool(
		s,
		env,
		&mcp.Tool{
			Name:        "dag_next",
			Description: "Select the highest-priority READY task using cooperative idle-wait scheduling (unblockers first, local over async, shorter estimate).",
			Annotations: feature.WriteAnnotations(false),
		},
		func(_ context.Context, _ *mcp.CallToolRequest, in NextInput) (NextOutput, error) {
			return f.handleNext(in)
		},
	)
}

func (f *Feature) registerTransitionAndStatus(s *mcp.Server, env feature.Env) {
	feature.AddSafeTool(
		s,
		env,
		&mcp.Tool{
			Name:        "dag_transition",
			Description: "Transition a task to a new state (RUNNING, WAITING, COMPLETED, HALTED, READY) with resource collision and anti-polling guards.",
			Annotations: feature.WriteAnnotations(false),
		},
		func(_ context.Context, _ *mcp.CallToolRequest, in TransitionInput) (TransitionOutput, error) {
			return f.handleTransition(in)
		},
	)

	feature.AddSafeTool(
		s,
		env,
		&mcp.Tool{
			Name:        "dag_status",
			Description: "Inspect all task states, counts, critical path, and independent branches for a DAG.",
			Annotations: feature.ReadOnlyAnnotations(),
		},
		func(_ context.Context, _ *mcp.CallToolRequest, in StatusInput) (StatusOutput, error) {
			return f.handleStatus(in)
		},
	)
}

func (f *Feature) registerRenderListDelete(s *mcp.Server, env feature.Env) {
	feature.AddSafeTool(
		s,
		env,
		&mcp.Tool{
			Name:        "dag_render",
			Description: "Render the task dependency graph and current task states as a Mermaid flowchart TD diagram.",
			Annotations: feature.ReadOnlyAnnotations(),
		},
		func(_ context.Context, _ *mcp.CallToolRequest, in RenderInput) (RenderOutput, error) {
			dag, err := f.storage.Load(in.DAGID)
			if err != nil {
				return RenderOutput{}, err
			}
			return RenderOutput{OK: true, DAGID: dag.DAGID, Mermaid: RenderMermaid(&dag)}, nil
		},
	)

	feature.AddSafeTool(
		s,
		env,
		&mcp.Tool{
			Name:        "dag_list",
			Description: "List all stored task dependency graphs and their completion progress.",
			Annotations: feature.ReadOnlyAnnotations(),
		},
		func(_ context.Context, _ *mcp.CallToolRequest, _ ListInput) (ListOutput, error) {
			dags, err := f.storage.List()
			if err != nil {
				return ListOutput{}, err
			}
			return ListOutput{OK: true, DAGs: dags}, nil
		},
	)

	feature.AddSafeTool(
		s,
		env,
		&mcp.Tool{
			Name:        "dag_delete",
			Description: "Delete a stored task dependency graph and its journal.",
			Annotations: feature.DestructiveAnnotations(true),
		},
		func(_ context.Context, _ *mcp.CallToolRequest, in DeleteInput) (DeleteOutput, error) {
			deleted, err := f.storage.Delete(in.DAGID)
			if err != nil {
				return DeleteOutput{}, err
			}
			return DeleteOutput{OK: true, DAGID: in.DAGID, Deleted: deleted}, nil
		},
	)
}

// Close is a no-op because locks are per-operation.
func (f *Feature) Close() error {
	return nil
}
