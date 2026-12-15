// Package workflowstore saves and reads the workflows of an account. A workflow
// is stored as a tree of nodes: the trigger is its root, the reactions before the
// condition and the condition itself are children of the trigger, and the
// reactions of a branch are children of the condition. Siblings run in the order
// of their position.
package workflowstore

import (
	"context"
	"errors"
	"strings"
	"time"

	"area/server/catalogue"
	"area/server/db/store"
	"area/server/hooks"
	"area/server/workflow"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

// ErrNotFound says that the owner has no such workflow, whether or not somebody
// else has one with that id.
var ErrNotFound = errors.New("workflow not found")

// Draft is what an owner saves.
type Draft struct {
	Name     string
	Workflow workflow.Workflow
}

// Service reads and writes workflows, each call for one owner.
type Service struct {
	pool *pgxpool.Pool
	q    *store.Queries
	reg  *catalogue.Registry
}

func New(pool *pgxpool.Pool, reg *catalogue.Registry) *Service {
	return &Service{pool: pool, q: store.New(pool), reg: reg}
}

// Check returns every rule the draft breaks, or nil when it may be saved.
func (s *Service) Check(d Draft) workflow.Errors {
	return append(workflow.CheckName(strings.TrimSpace(d.Name)), workflow.Validate(s.reg, d.Workflow)...)
}

// checkFor returns every rule the draft breaks for this owner: those of Check, then
// the settings that a node's own service refuses.
func (s *Service) checkFor(ctx context.Context, owner int64, d Draft) workflow.Errors {
	if errs := s.Check(d); errs != nil {
		return errs
	}
	return s.refused(ctx, owner, d.Workflow)
}

// Create saves a new workflow, not enabled. A draft that Check or the services of
// its nodes refuse is returned as a workflow.Errors.
func (s *Service) Create(ctx context.Context, owner int64, d Draft) (store.Workflow, error) {
	if errs := s.checkFor(ctx, owner, d); errs != nil {
		return store.Workflow{}, errs
	}
	var saved store.Workflow
	err := pgx.BeginFunc(ctx, s.pool, func(tx pgx.Tx) error {
		q := s.q.WithTx(tx)
		var err error
		saved, err = q.CreateWorkflow(ctx, store.CreateWorkflowParams{OwnerID: owner, Name: strings.TrimSpace(d.Name)})
		if err != nil {
			return err
		}
		return s.insertNodes(ctx, q, saved.ID, d.Workflow)
	})
	return saved, err
}

// Update replaces the name and the nodes of a workflow, and leaves whether it is
// enabled as it was. It refuses a draft as Create does, and returns ErrNotFound.
func (s *Service) Update(ctx context.Context, owner, id int64, d Draft) (store.Workflow, error) {
	if errs := s.checkFor(ctx, owner, d); errs != nil {
		return store.Workflow{}, errs
	}
	var saved store.Workflow
	err := pgx.BeginFunc(ctx, s.pool, func(tx pgx.Tx) error {
		q := s.q.WithTx(tx)
		var err error
		// First, since it locks the row: two updates then replace the nodes in turn.
		saved, err = q.RenameWorkflow(ctx, store.RenameWorkflowParams{ID: id, OwnerID: owner, Name: strings.TrimSpace(d.Name)})
		if errors.Is(err, pgx.ErrNoRows) {
			return ErrNotFound
		} else if err != nil {
			return err
		}
		if _, err := q.DeleteNodes(ctx, id); err != nil {
			return err
		}
		return s.insertNodes(ctx, q, id, d.Workflow)
	})
	return saved, err
}

// Get returns one workflow of the owner, or ErrNotFound.
func (s *Service) Get(ctx context.Context, owner, id int64) (store.Workflow, error) {
	w, err := s.q.GetWorkflow(ctx, store.GetWorkflowParams{ID: id, OwnerID: owner})
	if errors.Is(err, pgx.ErrNoRows) {
		return w, ErrNotFound
	}
	return w, err
}

// List returns at most limit workflows of the owner whose id is above after,
// oldest first.
func (s *Service) List(ctx context.Context, owner, after int64, limit int32) ([]store.Workflow, error) {
	return s.q.ListWorkflows(ctx, store.ListWorkflowsParams{OwnerID: owner, AfterID: after, PageSize: limit})
}

// Nodes returns the nodes of several workflows in one query. It does not check
// who owns them: pass only ids that Get, List or a save returned.
func (s *Service) Nodes(ctx context.Context, ids []int64) (map[int64][]store.Node, error) {
	nodes, err := s.q.ListNodesOfWorkflows(ctx, ids)
	if err != nil {
		return nil, err
	}
	byWorkflow := make(map[int64][]store.Node, len(ids))
	for _, n := range nodes {
		byWorkflow[n.WorkflowID] = append(byWorkflow[n.WorkflowID], n)
	}
	return byWorkflow, nil
}

// LastChecked returns when the trigger of each of several workflows was last
// checked, leaving out those never checked. Like Nodes, it does not check who owns
// them.
func (s *Service) LastChecked(ctx context.Context, ids []int64) (map[int64]time.Time, error) {
	return hooks.LastChecked(ctx, s.pool, ids)
}
