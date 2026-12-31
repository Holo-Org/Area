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
	"strconv"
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
}

// Run is one occurrence to execute a workflow for.
type Run struct {
	ID       int64
	Owner    int64
	Workflow workflow.Workflow
	// Trigger holds the keys the occurrence published.
	Trigger map[string]string
}

// DefaultTimeout bounds one REAction. The connectors' own HTTP timeouts are shorter,
// and one REAction may take several requests.
const DefaultTimeout = 30 * time.Second

// Engine performs REActions through the connectors it is given.
type Engine struct {
	// REActions maps an identifier of the catalogue, such as "discord.post_message",
	// to the connector that performs it.
	REActions map[string]connectors.REAction
	Timeout   time.Duration // DefaultTimeout when zero
	Log       *slog.Logger  // slog.Default() when nil
}

// Execute performs a run to its end. It returns an error, and no outcome, only when
// ctx ended first: the run is then unfinished, and executing it again hands each
// connector the same key as before, so that a service which honours it does not do
// the work twice.
func (e *Engine) Execute(ctx context.Context, r Run) (Outcome, error) {
	x := &execution{Engine: e, run: r, values: workflow.Values{"trigger": r.Trigger}, next: 2}
	if err := x.chain(ctx, r.Workflow.Reactions); err != nil || x.ended() {
		return x.outcome, err
	}
	if c := r.Workflow.Condition; c != nil {
		branch := c.Else
		if _, holds := c.Evaluate(x.values); holds {
			branch = c.Then
		}
		if err := x.chain(ctx, branch); err != nil || x.ended() {
			return x.outcome, err
		}
	}
	return Outcome{Status: Succeeded}, nil
}

type execution struct {
	*Engine
	run     Run
	values  workflow.Values
	next    int // the number of the next node on this path
	outcome Outcome
}

func (x *execution) ended() bool { return x.outcome.Status != "" }

// chain performs reactions in order until one of them ends the run.
func (x *execution) chain(ctx context.Context, reactions []workflow.Reaction) error {
	for _, r := range reactions {
		node := "node_" + strconv.Itoa(x.next)
		x.next++
		if err := x.perform(ctx, node, r); err != nil || x.ended() {
			return err
		}
	}
	return nil
}

func (x *execution) perform(ctx context.Context, node string, r workflow.Reaction) error {
	params, missing, err := workflow.Render(r.Settings, x.values)
	switch {
	case err != nil:
		x.fail(node, r, err)
		return nil
	case missing != nil:
		x.outcome = Outcome{Status: Stopped, Reason: fmt.Sprintf("%s needs %s, which has no value in this run", node, missing)}
		return nil
	}
	connector, ok := x.REActions[r.REAction]
	if !ok {
		x.fail(node, r, errors.New("no connector performs it"))
		return nil
	}

	timeout := x.Timeout
	if timeout <= 0 {
		timeout = DefaultTimeout
	}
	pctx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()
	published, err := connector.Perform(pctx, connectors.Call{
		Owner: x.run.Owner, Key: fmt.Sprintf("run %d %s", x.run.ID, node), Params: params,
	})
	if err != nil {
		if ctx.Err() != nil {
			return fmt.Errorf("run %d was interrupted at %s: %w", x.run.ID, node, ctx.Err())
		}
		x.fail(node, r, err)
		return nil
	}
	x.values[node] = published
	return nil
}

// fail ends the run at a node. Only a ParamError is written for the owner to read;
// the detail of any other error is logged for the operator.
func (x *execution) fail(node string, r workflow.Reaction, err error) {
	x.outcome = Outcome{Status: Failed, Reason: node + ": the service did not perform " + r.REAction}
	var refused *connectors.ParamError
	if errors.As(err, &refused) {
		x.outcome.Reason = fmt.Sprintf("%s: %s: %s", node, refused.Param, refused.Message)
	}
	log := x.Log
	if log == nil {
		log = slog.Default()
	}
	log.Warn("a reaction failed", "run", x.run.ID, "node", node, "reaction", r.REAction, "err", err)
}
