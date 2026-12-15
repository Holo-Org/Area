package workflowstore

import (
	"context"
	"errors"
	"strconv"

	"area/server/catalogue"
	"area/server/connectors"
	"area/server/workflow"
)

// refused asks the service of each node whether the owner could use its settings.
// A node is asked only once every required parameter is set, since a draft may be
// saved half filled, and outside any transaction, since it calls the service. Only
// a *connectors.ParamError refuses the save: when the service cannot tell, because
// it is not configured or does not answer, the save goes on and the run checks again.
func (s *Service) refused(ctx context.Context, owner int64, w workflow.Workflow) workflow.Errors {
	var errs workflow.Errors
	ask := func(path string, check catalogue.Check, params []catalogue.Param, settings map[string]string) {
		if check == nil {
			return
		}
		for _, p := range params {
			if p.Required && settings[p.ID] == "" {
				return
			}
		}
		var refusal *connectors.ParamError
		if err := check(ctx, owner, settings); errors.As(err, &refusal) {
			errs = append(errs, workflow.Error{Code: workflow.SettingRefused, Path: path + "." + refusal.Param, Message: refusal.Message})
		}
	}
	chain := func(name string, reactions []workflow.Reaction) {
		for i, r := range reactions {
			a, _ := s.reg.REAction(r.REAction)
			ask(name+"["+strconv.Itoa(i)+"]", a.Check, a.Params, r.Settings)
		}
	}

	a, _ := s.reg.Action(w.Trigger.Action)
	ask("trigger", a.Check, a.Params, w.Trigger.Settings)
	chain("reactions", w.Reactions)
	if c := w.Condition; c != nil {
		chain("then", c.Then)
		chain("else", c.Else)
	}
	return errs
}
