// Package engine executes a workflow for one occurrence of its trigger: it performs
// the reactions in order, evaluates the condition and follows one of its branches.
//
// It evaluates no code of the owner's. A setting is data in which key paths are
// substituted once, and each REAction escapes what it is given for its own service.
package engine

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"time"

	"area/server/connectors"
	"area/server/workflow"
)

// Status is how a run ended.
type Status string

const (
	// Succeeded is also how a run ends whose branch holds no reaction.
	Succeeded Status = "succeeded"
	// Failed means that a service did not do what a reaction asked.
	Failed Status = "failed"
	// Stopped means that a value a reaction needs was never published. Trying again
	// would stop the same way.
	Stopped Status = "stopped"
)

// Outcome is how a run ended, and why when it did not succeed.
type Outcome struct {
	Status Status
	// Reason is an English sentence fit for the workflow's owner, empty when the run
	// succeeded. It holds no value that a node published.
	Reason string
	// Node is the reaction that failed or stopped the run, empty when none did.
	Node string
	// Missing is the key path without a value, such as "trigger.location", when the
	// run stopped.
	Missing string
}

// Changed is the outcome of a run whose workflow was saved again before it was over:
// its occurrence was never meant for the new nodes.
var Changed = Outcome{Status: Failed, Reason: "the workflow changed before this run was over"}

// Run is one occurrence to execute a workflow for.
type Run struct {
	ID       int64
	Owner    int64
	Workflow workflow.Workflow
	// Trigger holds the keys the occurrence published.
	Trigger map[string]string
	// Record is what an earlier, interrupted execution of the same workflow already
	// did. It is empty the first time.
	Record Record
	// Save keeps the record after each reaction, so that an interrupted run goes on
	// from there. Nil keeps nothing.
	Save func(context.Context, Record) error
}

// DefaultTimeout bounds one REAction. The connectors' own HTTP timeouts are shorter,
// and one REAction may take several requests.
const DefaultTimeout = 30 * time.Second

// Engine performs REActions through the connectors it is given.
type Engine struct {
	// REActions maps an identifier of the catalogue, such as "discord.post_message",
	// to the connector that performs it.
	REActions map[string]connectors.REAction
	Timeout   time.Duration    // DefaultTimeout when zero
	Now       func() time.Time // time.Now when nil
	Log       *slog.Logger     // slog.Default() when nil
}

// Execute performs a run to its end, and returns how it ended with what it did. It
// returns an error only when the run is left unfinished, because ctx ended or Save
// failed. Executing it again then hands each connector the same key as before, so that
// a service which honours it does not do the work twice.
func (e *Engine) Execute(ctx context.Context, r Run) (Outcome, Record, error) {
	x := &execution{Engine: e, run: r, record: r.Record, values: workflow.Values{"trigger": r.Trigger}}
	if untouched := newRecord(r.Workflow); len(x.record.Nodes) == 0 {
		x.record = untouched
	} else if !sameNodes(x.record, untouched) {
		return Changed, x.record, nil
	}
	err := x.walk(ctx)
	if err == nil && !x.ended() {
		x.outcome.Status = Succeeded
	}
	return x.outcome, x.record, err
}

type execution struct {
	*Engine
	run     Run
	record  Record
	values  workflow.Values
	outcome Outcome
}

func (x *execution) ended() bool { return x.outcome.Status != "" }

func (x *execution) walk(ctx context.Context) error {
	w := x.run.Workflow
	if err := x.chain(ctx, x.record.Nodes[:len(w.Reactions)], w.Reactions); err != nil || x.ended() {
		return err
	}
	c := w.Condition
	if c == nil {
		return nil
	}
	if x.record.Condition == nil {
		x.record.Condition = x.decide(*c)
	}
	then := x.record.Nodes[len(w.Reactions):][:len(c.Then)]
	otherwise := x.record.Nodes[len(w.Reactions)+len(c.Then):]
	if x.record.Condition.Holds {
		skip(otherwise)
		return x.chain(ctx, then, c.Then)
	}
	skip(then)
	return x.chain(ctx, otherwise, c.Else)
}

func (x *execution) decide(c workflow.Condition) *Condition {
	now := time.Now
	if x.Now != nil {
		now = x.Now
	}
	results, holds := c.Evaluate(x.values)
	decided := &Condition{Connective: c.Connective, Holds: holds, At: now().UTC()}
	for i, cmp := range c.Comparisons {
		decided.Comparisons = append(decided.Comparisons, Comparison{
			KeyPath: cmp.KeyPath, Comparison: cmp.Comparison, Holds: results[i],
		})
	}
	return decided
}

func skip(nodes []Node) {
	for i := range nodes {
		nodes[i].State = Skipped
	}
}

// chain performs reactions in order until one of them ends the run.
func (x *execution) chain(ctx context.Context, nodes []Node, reactions []workflow.Reaction) error {
	for i := range nodes {
		n := &nodes[i]
		if n.State != Done {
			if err := x.perform(ctx, n, reactions[i].Settings); err != nil || x.ended() {
				return err
			}
		}
		x.values[n.Name] = n.Published
	}
	return nil
}

func (x *execution) perform(ctx context.Context, n *Node, settings map[string]string) error {
	params, missing, err := workflow.Render(settings, x.values)
	switch {
	case err != nil:
		x.fail(n, err)
		return nil
	case missing != nil:
		n.State = StateStopped
		x.outcome = Outcome{
			Status: Stopped, Node: n.Name, Missing: missing.String(),
			Reason: fmt.Sprintf("%s needs %s, which has no value in this run", n.Name, missing),
		}
		return nil
	}
	connector, ok := x.REActions[n.REAction]
	if !ok {
		x.fail(n, errors.New("no connector performs it"))
		return nil
	}

	timeout := x.Timeout
	if timeout <= 0 {
		timeout = DefaultTimeout
	}
	pctx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()
	published, err := connector.Perform(pctx, connectors.Call{
		Owner: x.run.Owner, Key: fmt.Sprintf("run %d %s", x.run.ID, n.Name), Params: params,
	})
	if err != nil {
		if ctx.Err() != nil {
			return fmt.Errorf("run %d was interrupted at %s: %w", x.run.ID, n.Name, ctx.Err())
		}
		x.fail(n, err)
		return nil
	}
	n.State, n.Published = Done, published
	if x.run.Save == nil {
		return nil
	}
	if err := x.run.Save(ctx, x.record); err != nil {
		return fmt.Errorf("save run %d after %s: %w", x.run.ID, n.Name, err)
	}
	return nil
}

// fail ends the run at a node. Only a ParamError is written for the owner to read;
// the detail of any other error is logged for the operator.
func (x *execution) fail(n *Node, err error) {
	n.State = StateFailed
	x.outcome = Outcome{Status: Failed, Node: n.Name, Reason: n.Name + ": the service did not perform " + n.REAction}
	var refused *connectors.ParamError
	if errors.As(err, &refused) {
		x.outcome.Reason = fmt.Sprintf("%s: %s: %s", n.Name, refused.Param, refused.Message)
	}
	log := x.Log
	if log == nil {
		log = slog.Default()
	}
	log.Warn("a reaction failed", "run", x.run.ID, "node", n.Name, "reaction", n.REAction, "err", err)
}
