package taskdag

import (
	"time"

	"github.com/berquerant/agent-skills/mcp/internal/guard"
	"github.com/berquerant/agent-skills/mcp/internal/store"
)

func (f *Feature) handleCreate(in CreateInput) (CreateOutput, error) {
	if err := guard.CheckNoSecrets(in.DAGID, in.Name); err != nil {
		return CreateOutput{}, err
	}
	for _, t := range in.Tasks {
		if err := guard.CheckPathAllowed(t.Resource); err != nil {
			return CreateOutput{}, err
		}
		if err := guard.CheckNoSecrets(t.ID, t.Title, t.Resource, t.Note); err != nil {
			return CreateOutput{}, err
		}
	}
	dagID := in.DAGID
	if dagID == "" {
		dagID = "dag-" + store.GenerateID()
	}
	nowStr := f.clock.Now().UTC().Format(time.RFC3339)
	tasks, err := ValidateAndInitTasks(in.Tasks, nowStr)
	if err != nil {
		return CreateOutput{}, err
	}

	dag := DAG{
		DAGID:     dagID,
		Name:      in.Name,
		CreatedAt: nowStr,
		UpdatedAt: nowStr,
		Tasks:     tasks,
	}
	if err := f.storage.Create(dag); err != nil {
		return CreateOutput{}, err
	}

	ready := []string{}
	blocked := []string{}
	for _, t := range tasks {
		if t.State == StateReady {
			ready = append(ready, t.ID)
		} else {
			blocked = append(blocked, t.ID)
		}
	}
	return CreateOutput{
		OK:                 true,
		DAGID:              dagID,
		Name:               in.Name,
		TotalTasks:         len(tasks),
		ReadyTasks:         ready,
		BlockedTasks:       blocked,
		CriticalPath:       ComputeCriticalPath(tasks),
		IndependentStreams: len(ComputeIndependentBranches(tasks)),
	}, nil
}

func (f *Feature) handleNext(in NextInput) (NextOutput, error) {
	dag, err := f.storage.Load(in.DAGID)
	if err != nil {
		return NextOutput{}, err
	}
	out, mutated := SelectNext(&dag, f.clock.Now())
	if !mutated || out.Task == nil {
		return out, nil
	}
	_, err = f.storage.Update(in.DAGID, func(locked *DAG) (*JournalEntry, error) {
		var stillMutated bool
		out, stillMutated = SelectNext(locked, f.clock.Now())
		if !stillMutated || out.Task == nil {
			return nil, nil
		}
		return &JournalEntry{
			Timestamp: f.clock.Now().UTC().Format(time.RFC3339),
			TaskID:    out.Task.ID,
			From:      StateWaiting,
			To:        StateReady,
			Note:      "auto-awakened after poll interval elapsed",
		}, nil
	})
	return out, err
}

func (f *Feature) handleTransition(in TransitionInput) (TransitionOutput, error) {
	var out TransitionOutput
	_, err := f.storage.Update(in.DAGID, func(dag *DAG) (*JournalEntry, error) {
		res, err := ApplyTransition(dag, in, f.clock.Now())
		if err != nil {
			return nil, err
		}
		out = TransitionOutput{
			OK:                true,
			DAGID:             dag.DAGID,
			Task:              res.Task,
			PromotedTasks:     res.PromotedTasks,
			HaltedDescendants: res.HaltedDescendants,
			PipelineStatus:    SummarizePipelineStatus(dag.Tasks),
		}
		return &res.Journal, nil
	})
	return out, err
}

func (f *Feature) handleStatus(in StatusInput) (StatusOutput, error) {
	dag, err := f.storage.Load(in.DAGID)
	if err != nil {
		return StatusOutput{}, err
	}
	branches := ComputeIndependentBranches(dag.Tasks)
	if branches == nil {
		branches = [][]string{}
	}
	crit := ComputeCriticalPath(dag.Tasks)
	if crit == nil {
		crit = []string{}
	}
	return StatusOutput{
		OK:                  true,
		DAG:                 dag,
		Counts:              CountStates(dag.Tasks),
		CriticalPath:        crit,
		IndependentBranches: branches,
		PipelineStatus:      SummarizePipelineStatus(dag.Tasks),
	}, nil
}
