package graph

import (
	"strings"

	"area/server/catalogue"
	"area/server/graph/model"
)

func localeOf(l model.Locale) catalogue.Locale {
	return catalogue.Locale(strings.ToLower(string(l)))
}

func enum[To ~string, From ~string](v From) To { return To(strings.ToUpper(string(v))) }

func enums[To ~string, From ~string](vs []From) []To {
	out := make([]To, len(vs))
	for i, v := range vs {
		out[i] = enum[To](v)
	}
	return out
}

func catalogueModel(reg *catalogue.Registry, l catalogue.Locale) *model.Catalogue {
	out := &model.Catalogue{Services: []*model.Service{}, Comparisons: []*model.Comparison{}}
	for _, s := range reg.Services() {
		ms := &model.Service{
			ID:          s.ID,
			Name:        s.Name.In(l),
			Description: s.Description.In(l),
			Actions:     []*model.Action{},
			Reactions:   []*model.REAction{},
		}
		if s.Provider != "" {
			ms.Provider = &s.Provider
		}
		for _, a := range s.Actions {
			ms.Actions = append(ms.Actions, &model.Action{
				ID: a.ID, Name: a.Name.In(l), Description: a.Description.In(l),
				Parameters: parametersModel(a.Params, l), Keys: keysModel(a.Keys, l),
			})
		}
		for _, a := range s.REActions {
			ms.Reactions = append(ms.Reactions, &model.REAction{
				ID: a.ID, Name: a.Name.In(l), Description: a.Description.In(l),
				Parameters: parametersModel(a.Params, l), Keys: keysModel(a.Keys, l),
			})
		}
		out.Services = append(out.Services, ms)
	}
	for _, c := range reg.Comparisons() {
		out.Comparisons = append(out.Comparisons, &model.Comparison{
			ID:        c.ID,
			Label:     c.Label.In(l),
			Kinds:     enums[model.Kind](c.Kinds),
			RightSide: enum[model.RightSide](c.Right),
			Units:     enums[model.Unit](c.Units),
		})
	}
	return out
}

func parametersModel(ps []catalogue.Param, l catalogue.Locale) []*model.Parameter {
	out := make([]*model.Parameter, len(ps))
	for i, p := range ps {
		out[i] = &model.Parameter{
			ID:              p.ID,
			Label:           p.Label.In(l),
			Kind:            enum[model.Kind](p.Kind),
			Required:        p.Required,
			AcceptsKeyPaths: p.KeyPaths,
			Destination:     p.Destination,
			Options:         optionsModel(p.Options, l),
			LookedUp:        p.Lookup != nil,
		}
	}
	return out
}

func keysModel(ks []catalogue.Key, l catalogue.Locale) []*model.Key {
	out := make([]*model.Key, len(ks))
	for i, k := range ks {
		out[i] = &model.Key{ID: k.ID, Label: k.Label.In(l), Kind: enum[model.Kind](k.Kind), Presence: enum[model.Presence](k.Presence)}
	}
	return out
}

func optionsModel(os []catalogue.Option, l catalogue.Locale) []*model.Option {
	out := make([]*model.Option, len(os))
	for i, o := range os {
		out[i] = &model.Option{Value: o.Value, Label: o.Label.In(l)}
	}
	return out
}

func parameterOf(reg *catalogue.Registry, component, parameter string) (catalogue.Param, bool) {
	var params []catalogue.Param
	if a, ok := reg.Action(component); ok {
		params = a.Params
	} else if a, ok := reg.REAction(component); ok {
		params = a.Params
	}
	for _, p := range params {
		if p.ID == parameter {
			return p, true
		}
	}
	return catalogue.Param{}, false
}
