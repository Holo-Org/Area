package catalogue

import (
	"errors"
	"fmt"
	"regexp"
	"slices"
)

var identifier = regexp.MustCompile(`^[a-z][a-z0-9_]{0,63}$`)

// Registry is the immutable set of services New was given and of the
// comparisons. What it returns shares its memory and must not be modified.
type Registry struct {
	services    []Service
	actions     map[string]Action
	reactions   map[string]REAction
	comparisons []Comparison
}

// New refuses services that break the rules their types state, and reports
// every one it finds.
func New(services ...Service) (*Registry, error) {
	r := &Registry{
		services:    slices.Clone(services),
		actions:     map[string]Action{},
		reactions:   map[string]REAction{},
		comparisons: comparisons(),
	}
	var errs []error
	seen := map[string]bool{}
	for _, s := range services {
		if seen[s.ID] {
			errs = append(errs, fmt.Errorf("service %q is declared twice", s.ID))
		}
		seen[s.ID] = true
		errs = append(errs, checkService(s)...)
		for _, a := range s.Actions {
			r.actions[a.ID] = a
		}
		for _, a := range s.REActions {
			r.reactions[a.ID] = a
		}
	}
	if err := errors.Join(errs...); err != nil {
		return nil, err
	}
	return r, nil
}

func (r *Registry) Services() []Service { return r.services }

func (r *Registry) Action(id string) (Action, bool) {
	a, ok := r.actions[id]
	return a, ok
}

func (r *Registry) REAction(id string) (REAction, bool) {
	a, ok := r.reactions[id]
	return a, ok
}

func (r *Registry) Comparisons() []Comparison { return r.comparisons }

func (r *Registry) Comparison(id string) (Comparison, bool) {
	for _, c := range r.comparisons {
		if c.ID == id {
			return c, true
		}
	}
	return Comparison{}, false
}

func checkService(s Service) []error {
	var errs []error
	fail := func(format string, args ...any) {
		errs = append(errs, fmt.Errorf("service %q: %s", s.ID, fmt.Sprintf(format, args...)))
	}
	if !identifier.MatchString(s.ID) {
		fail("identifier must match %s", identifier)
	}
	if !s.Name.complete() || !s.Description.complete() {
		fail("name and description are needed in every locale")
	}
	if s.Provider != "" && !identifier.MatchString(s.Provider) {
		fail("provider %q must match %s", s.Provider, identifier)
	}
	names := map[string]bool{}
	component := func(id string, name, description Localized, params []Param, keys []Key, kind string) {
		prefix := s.ID + "."
		if len(id) <= len(prefix) || id[:len(prefix)] != prefix || !identifier.MatchString(id[len(prefix):]) {
			fail("%s %q must be %s followed by a name matching %s", kind, id, prefix, identifier)
		}
		if names[id] {
			fail("%s %q reuses an identifier of the service", kind, id)
		}
		names[id] = true
		errs = append(errs, checkComponent(id, name, description, params, keys, kind == "action")...)
	}
	for _, a := range s.Actions {
		component(a.ID, a.Name, a.Description, a.Params, a.Keys, "action")
	}
	for _, a := range s.REActions {
		component(a.ID, a.Name, a.Description, a.Params, a.Keys, "reaction")
	}
	return errs
}

func checkComponent(id string, name, description Localized, params []Param, keys []Key, isAction bool) []error {
	var errs []error
	fail := func(format string, args ...any) {
		errs = append(errs, fmt.Errorf("%s: %s", id, fmt.Sprintf(format, args...)))
	}
	if !name.complete() || !description.complete() {
		fail("name and description are needed in every locale")
	}
	seen := map[string]bool{}
	for _, p := range params {
		if !identifier.MatchString(p.ID) {
			fail("parameter %q must match %s", p.ID, identifier)
		}
		if seen[p.ID] {
			fail("parameter %q is declared twice", p.ID)
		}
		seen[p.ID] = true
		pfail := func(format string, args ...any) { fail("parameter %q: %s", p.ID, fmt.Sprintf(format, args...)) }
		if !p.Label.complete() {
			pfail("label is needed in every locale")
		}
		if !p.Kind.Valid() {
			pfail("unknown kind %q", p.Kind)
		}
		if p.Destination && p.KeyPaths {
			pfail("a destination accepts no key path")
		}
		if isAction && p.KeyPaths {
			pfail("an action has no node before it, so it accepts no key path")
		}
		switch {
		case p.Kind != Choice && (len(p.Options) > 0 || p.Lookup != nil):
			pfail("only a choice has options")
		case p.Kind == Choice && (len(p.Options) > 0) == (p.Lookup != nil):
			pfail("a choice declares its options or a lookup, and not both")
		}
		values := map[string]bool{}
		for _, o := range p.Options {
			if o.Value == "" || values[o.Value] {
				pfail("option %q is empty or declared twice", o.Value)
			}
			values[o.Value] = true
			if !o.Label.complete() {
				pfail("option %q needs a label in every locale", o.Value)
			}
		}
	}
	seen = map[string]bool{}
	for _, k := range keys {
		if !identifier.MatchString(k.ID) {
			fail("key %q must match %s", k.ID, identifier)
		}
		if seen[k.ID] {
			fail("key %q is declared twice", k.ID)
		}
		seen[k.ID] = true
		if !k.Label.complete() {
			fail("key %q needs a label in every locale", k.ID)
		}
		if !k.Kind.Valid() {
			fail("key %q has unknown kind %q", k.ID, k.Kind)
		}
		if !k.Presence.Valid() {
			fail("key %q has unknown presence %q", k.ID, k.Presence)
		}
	}
	return errs
}
