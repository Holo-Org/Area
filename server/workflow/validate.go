package workflow

import (
	"fmt"
	"maps"
	"slices"
	"strings"
	"unicode/utf8"

	"area/server/catalogue"
)

// CheckName returns the rule a workflow's name breaks, or nil.
func CheckName(name string) Errors {
	v := &validator{}
	switch n := utf8.RuneCountInString(name); {
	case n == 0:
		v.fail("name", NameRequired, "a workflow needs a name")
	case n > MaxNameLength:
		v.fail("name", NameTooLong, "a name holds at most %d characters", MaxNameLength)
	default:
		v.storable("name", name)
	}
	return v.errs
}

// Validate returns every rule the workflow breaks, or nil when it may be saved. A
// workflow over MaxNodes is refused for that alone, without reading its nodes.
// It does not check that a required parameter is filled in, nor the value of a
// choice: a draft may be saved incomplete.
func Validate(reg *catalogue.Registry, w Workflow) Errors {
	v := &validator{reg: reg}
	v.workflow(w)
	return v.errs
}

type validator struct {
	reg  *catalogue.Registry
	errs Errors
}

func (v *validator) fail(path string, code Code, format string, args ...any) {
	v.errs = append(v.errs, Error{Code: code, Path: path, Message: fmt.Sprintf(format, args...)})
}

type published struct {
	resolved bool
	keys     []catalogue.Key
}

type scope map[string]published

func (s scope) with(name string, p published) scope {
	next := make(scope, len(s)+1)
	for k, v := range s {
		next[k] = v
	}
	next[name] = p
	return next
}

func (v *validator) workflow(w Workflow) {
	nodes := 1 + len(w.Reactions)
	reactions := len(w.Reactions)
	if c := w.Condition; c != nil {
		nodes += 1 + len(c.Then) + len(c.Else)
		reactions += len(c.Then) + len(c.Else)
	}
	if nodes > MaxNodes {
		v.fail("workflow", TooManyNodes, "a workflow holds at most %d nodes, this one holds %d", MaxNodes, nodes)
		return
	}

	var trigger published
	if a, ok := v.reg.Action(w.Trigger.Action); ok {
		trigger = published{resolved: true, keys: a.Keys}
		v.settings("trigger", a.Params, w.Trigger.Settings, w.Trigger.Labels, nil)
	} else {
		v.fail("trigger", UnknownComponent, "no action is named %q", w.Trigger.Action)
	}

	sc := scope{"trigger": trigger}
	sc, next := v.chain("reactions", w.Reactions, sc, 2)

	switch c := w.Condition; {
	case c == nil && reactions == 0:
		v.fail("workflow", NoReaction, "a workflow keeps at least one reaction")
	case c != nil:
		v.condition(c, sc)
		v.chain("then", c.Then, sc, next)
		v.chain("else", c.Else, sc, next)
		if len(c.Then) == 0 && len(c.Else) == 0 {
			v.fail("condition", BothBranchesEmpty, "a condition whose two branches hold no reaction decides nothing")
		}
	}
}

func (v *validator) chain(name string, reactions []Reaction, sc scope, number int) (scope, int) {
	for i, r := range reactions {
		path := fmt.Sprintf("%s[%d]", name, i)
		var p published
		if a, ok := v.reg.REAction(r.REAction); ok {
			p = published{resolved: true, keys: a.Keys}
			v.settings(path, a.Params, r.Settings, r.Labels, sc)
		} else {
			v.fail(path, UnknownComponent, "no reaction is named %q", r.REAction)
		}
		sc = sc.with(fmt.Sprintf("node_%d", number), p)
		number++
	}
	return sc, number
}

func (v *validator) settings(path string, params []catalogue.Param, settings, labels map[string]string, sc scope) {
	for _, id := range sortedKeys(settings) {
		at := path + "." + id
		i := slices.IndexFunc(params, func(p catalogue.Param) bool { return p.ID == id })
		if i < 0 {
			v.fail(at, UnknownParameter, "no parameter is named %q", id)
			continue
		}
		v.parameter(at, params[i], settings[id], labels[id], sc)
	}
}

func sortedKeys(settings map[string]string) []string { return slices.Sorted(maps.Keys(settings)) }

func (v *validator) storable(path, text string) bool {
	if strings.ContainsRune(text, 0) {
		v.fail(path, InvalidCharacter, "a text cannot hold the NUL character")
		return false
	}
	return true
}

func (v *validator) parameter(path string, p catalogue.Param, value, label string, sc scope) {
	if !v.storable(path, value) || !v.storable(path, label) {
		return
	}
	parts, err := parse(value)
	if err != nil {
		v.fail(path, InvalidKeyPath, "%v", err)
		return
	}
	var refs []reference
	for _, part := range parts {
		if part.ref != nil {
			refs = append(refs, *part.ref)
		}
	}
	if len(refs) == 0 {
		if p.Lookup != nil && value != "" && label == "" {
			v.fail(path, LabelRequired, "a looked-up choice is saved with the label it was shown with")
		}
		return
	}
	switch {
	case p.Destination:
		v.fail(path, KeyPathNotAccepted, "a destination is chosen by the owner and accepts no key path")
		return
	case !p.KeyPaths:
		v.fail(path, KeyPathNotAccepted, "this parameter accepts no key path")
		return
	}
	text := p.Kind == catalogue.Text || p.Kind == catalogue.LongText
	if !text && len(parts) != 1 {
		v.fail(path, KindMismatch, "a %s parameter holds one key path and nothing else", p.Kind)
	}
	for _, ref := range refs {
		if ref.optional && p.Required {
			v.fail(path, OptionalNotAllowed, "{{ %s.%s? }} is allowed only on an optional parameter", ref.node, ref.key)
		}
		if kind, ok := v.resolve(path, ref, sc); ok && !fits(p.Kind, kind) {
			v.fail(path, KindMismatch, "{{ %s.%s }} is %s, which a %s parameter does not accept", ref.node, ref.key, kind, p.Kind)
		}
	}
}

func fits(param, key catalogue.Kind) bool {
	switch {
	case key == catalogue.File:
		return param == catalogue.File
	case param == catalogue.Text || param == catalogue.LongText:
		return true
	case param == catalogue.Date:
		return key == catalogue.Date || key == catalogue.DateTime
	default:
		return param == key
	}
}

func (v *validator) resolve(path string, ref reference, sc scope) (catalogue.Kind, bool) {
	node, ok := sc[ref.node]
	if !ok {
		v.fail(path, NotUpstream, "%s is not before this node on its path", ref.node)
		return "", false
	}
	if !node.resolved {
		return "", false
	}
	i := slices.IndexFunc(node.keys, func(k catalogue.Key) bool { return k.ID == ref.key })
	if i < 0 {
		v.fail(path, UnknownKey, "%s does not publish %q", ref.node, ref.key)
		return "", false
	}
	return node.keys[i].Kind, true
}

var valueNeeded = map[string]bool{
	"text.contains":            true,
	"text.does_not_contain":    true,
	"text.starts_with":         true,
	"text.does_not_start_with": true,
	"text.ends_with":           true,
	"text.does_not_end_with":   true,
}

func (v *validator) condition(c *Condition, sc scope) {
	if c.Connective != All && c.Connective != Any {
		v.fail("condition", UnknownConnective, "the connective is %q or %q, not %q", All, Any, c.Connective)
	}
	if n := len(c.Comparisons); n < 1 || n > MaxComparisons {
		v.fail("condition", ComparisonCount, "a condition holds 1 to %d comparisons, this one holds %d", MaxComparisons, n)
	}
	for i, cmp := range c.Comparisons {
		v.comparison(fmt.Sprintf("condition.comparisons[%d]", i), cmp, sc)
	}
}

func (v *validator) comparison(path string, c Comparison, sc scope) {
	if c.Value != nil && !v.storable(path, *c.Value) {
		return
	}
	var kind catalogue.Kind
	var known bool
	parts, err := parse(c.KeyPath)
	switch {
	case err != nil:
		v.fail(path, InvalidKeyPath, "%v", err)
	case len(parts) != 1 || parts[0].ref == nil:
		v.fail(path, LeftSide, "the left side is one key path with no text around it")
	default:
		ref := *parts[0].ref
		if ref.optional {
			v.fail(path, OptionalNotAllowed, "a comparison on a missing value never stops a run, so its key path takes no ?")
		}
		kind, known = v.resolve(path, ref, sc)
	}

	cmp, ok := v.reg.Comparison(c.Comparison)
	if !ok {
		v.fail(path, UnknownComparison, "no comparison is named %q", c.Comparison)
		return
	}
	if known && !cmp.AppliesTo(kind) {
		v.fail(path, ComparisonKind, "%q does not apply to %s", cmp.ID, kind)
	}
	switch cmp.Right {
	case catalogue.RightNone:
		if c.Value != nil {
			v.fail(path, ValueNotAllowed, "%q takes no value", cmp.ID)
		}
	case catalogue.RightSameKind:
		if known && cmp.AppliesTo(kind) && !slices.Contains([]catalogue.Kind{catalogue.Text, catalogue.LongText, catalogue.URL}, kind) {
			v.fail(path, UnknownComparison, "%q is not supported over %s yet", cmp.ID, kind)
			return
		}
		switch {
		case c.Value == nil:
			v.fail(path, ValueRequired, "%q needs a value", cmp.ID)
		case *c.Value == "" && valueNeeded[cmp.ID]:
			v.fail(path, EmptyValue, "%q needs a value that is not empty", cmp.ID)
		}
	default:
		v.fail(path, UnknownComparison, "%q is not supported yet", cmp.ID)
	}
}
