package graph

import "area/costlimit/graph/model"

// Resolver holds the in-memory data and the call counters (PROTOTYPE: no
// database). Counters are what the evidence files call "resolver calls".
type Resolver struct {
	Data  *Data
	Stats *Stats
}

// Data is the whole database: 1 user, 50 workflows, 20 nodes, 100 runs and
// 3 services per workflow. Runs are ordered newest first.
type Data struct {
	User      *model.User
	Workflows []*model.Workflow
	ByID      map[string]*model.Workflow
	Nodes     map[string][]*model.Node
	Runs      map[string][]*model.Run
	RunByID   map[string]*model.Run
	Services  map[string][]*model.Service
}

const (
	SeedWorkflows = 50
	SeedNodes     = 20 // = MaxNodes, the largest workflow the save-time check allows
	SeedRuns      = 100
	SeedServices  = 3
)

func NewData() *Data {
	d := &Data{
		User:     &model.User{ID: "u1", Email: "p1@example.test"},
		ByID:     map[string]*model.Workflow{},
		Nodes:    map[string][]*model.Node{},
		Runs:     map[string][]*model.Run{},
		RunByID:  map[string]*model.Run{},
		Services: map[string][]*model.Service{},
	}
	kinds := []model.NodeKind{model.NodeKindTrigger, model.NodeKindReaction, model.NodeKindCondition}
	statuses := []string{"SUCCEEDED", "FAILED", "SKIPPED"}
	for w := 1; w <= SeedWorkflows; w++ {
		wid := itoa("w", w)
		wf := &model.Workflow{ID: wid, Name: "Workflow " + itoa("", w), Enabled: w%2 == 1, OwnerID: d.User.ID}
		d.Workflows = append(d.Workflows, wf)
		d.ByID[wid] = wf
		for n := 1; n <= SeedNodes; n++ {
			d.Nodes[wid] = append(d.Nodes[wid], &model.Node{ID: wid + itoa("-n", n), Kind: kinds[n%3]})
		}
		for r := 1; r <= SeedRuns; r++ {
			run := &model.Run{ID: wid + itoa("-r", r), Status: statuses[r%3], WorkflowID: wid}
			d.Runs[wid] = append(d.Runs[wid], run)
			d.RunByID[run.ID] = run
		}
		for s := 1; s <= SeedServices; s++ {
			d.Services[wid] = append(d.Services[wid], &model.Service{ID: itoa("s", s), Name: itoa("Service ", s)})
		}
	}
	return d
}

func itoa(prefix string, n int) string {
	const digits = "0123456789"
	if n == 0 {
		return prefix + "0"
	}
	var b []byte
	for ; n > 0; n /= 10 {
		b = append([]byte{digits[n%10]}, b...)
	}
	return prefix + string(b)
}
