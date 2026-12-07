package graph

import (
	"context"
	"runtime"
	"sort"
	"sync"
	"sync/atomic"

	"github.com/99designs/gqlgen/complexity"
	"github.com/99designs/gqlgen/graphql"
	"github.com/vektah/gqlparser/v2/gqlerror"
)

// Stats counts what the server did. Not meant for production.
type Stats struct {
	mu        sync.Mutex
	resolvers map[string]*atomic.Int64 // resolver method -> calls
	fields    atomic.Int64             // every field gqlgen executed (AroundFields)
	lastCost  atomic.Int64             // cost computed for the last operation
	hasCost   atomic.Bool
	baseAlloc atomic.Uint64 // runtime TotalAlloc at the last Reset
}

func NewStats() *Stats { return &Stats{resolvers: map[string]*atomic.Int64{}} }

func (s *Stats) Call(name string) {
	s.mu.Lock()
	c, ok := s.resolvers[name]
	if !ok {
		c = &atomic.Int64{}
		s.resolvers[name] = c
	}
	s.mu.Unlock()
	c.Add(1)
}

func (s *Stats) Reset() {
	s.mu.Lock()
	s.resolvers = map[string]*atomic.Int64{}
	s.mu.Unlock()
	s.fields.Store(0)
	s.lastCost.Store(0)
	s.hasCost.Store(false)
	var m runtime.MemStats
	runtime.ReadMemStats(&m)
	s.baseAlloc.Store(m.TotalAlloc)
}

type Snapshot struct {
	ResolverCalls   int64            `json:"resolver_calls"`
	ByResolver      map[string]int64 `json:"by_resolver"`
	FieldsExecuted  int64            `json:"fields_executed"`
	ComputedCost    *int64           `json:"computed_cost"`
	AllocBytes      uint64           `json:"alloc_bytes_since_reset"`
	SysBytes        uint64           `json:"go_sys_bytes"`
	ResolverOrdered []string         `json:"-"`
}

func (s *Stats) Snapshot() Snapshot {
	s.mu.Lock()
	defer s.mu.Unlock()
	var m runtime.MemStats
	runtime.ReadMemStats(&m)
	snap := Snapshot{AllocBytes: m.TotalAlloc - s.baseAlloc.Load(), SysBytes: m.Sys, ByResolver: map[string]int64{}, FieldsExecuted: s.fields.Load()}
	for k, v := range s.resolvers {
		n := v.Load()
		snap.ByResolver[k] = n
		snap.ResolverCalls += n
		snap.ResolverOrdered = append(snap.ResolverOrdered, k)
	}
	sort.Strings(snap.ResolverOrdered)
	if s.hasCost.Load() {
		c := s.lastCost.Load()
		snap.ComputedCost = &c
	}
	return snap
}

// FieldCounter counts every field gqlgen executes (resolvers and plain struct
// fields alike): graphql.FieldInterceptor.
type FieldCounter struct{ S *Stats }

func (FieldCounter) ExtensionName() string                   { return "FieldCounter" }
func (FieldCounter) Validate(graphql.ExecutableSchema) error { return nil }
func (f FieldCounter) InterceptField(ctx context.Context, next graphql.Resolver) (any, error) {
	f.S.fields.Add(1)
	return next(ctx)
}

// CostProbe computes the cost with complexity.Calculate, the call the stock
// extension.ComplexityLimit makes, and keeps it for /debug/stats. It does not
// reject anything. Placed before the limit so that it also sees refused
// operations. The stock limit's own number is in its error message; run.sh
// checks that the two agree.
type CostProbe struct {
	S  *Stats
	es graphql.ExecutableSchema
}

func NewCostProbe(s *Stats) *CostProbe { return &CostProbe{S: s} }

func (*CostProbe) ExtensionName() string { return "CostProbe" }
func (p *CostProbe) Validate(es graphql.ExecutableSchema) error {
	p.es = es
	return nil
}
func (p *CostProbe) MutateOperationContext(ctx context.Context, opCtx *graphql.OperationContext) *gqlerror.Error {
	op := opCtx.Doc.Operations.ForName(opCtx.OperationName)
	p.S.lastCost.Store(int64(complexity.Calculate(ctx, p.es, op, opCtx.Variables)))
	p.S.hasCost.Store(true)
	return nil
}
