package workflow

import (
	"strings"

	"golang.org/x/text/cases"
)

// Values holds what each node of a run published, by node name then by key. A key
// a node did not publish is missing, which an empty text is not.
type Values map[string]map[string]string

func (v Values) of(ref reference) (string, bool) {
	value, ok := v[ref.node][ref.key]
	return value, ok
}

// Missing is a strict reference to a value that no node published.
type Missing struct{ Node, Key string }

func (m Missing) String() string { return m.Node + "." + m.Key }

// Render substitutes the key paths of the settings of a reaction in a single pass:
// a value that itself holds {{ … }} stays as it is. An optional reference to a
// missing value stands for empty text, or leaves the parameter out of the result
// when the setting holds nothing else. The first strict one, in the order of the
// parameters' identifiers, is returned as missing.
func Render(settings map[string]string, v Values) (rendered map[string]string, missing *Missing, err error) {
	rendered = make(map[string]string, len(settings))
	for _, id := range sortedKeys(settings) {
		parts, err := parse(settings[id])
		if err != nil {
			return nil, nil, err
		}
		var b strings.Builder
		unset := false
		for _, p := range parts {
			if p.ref == nil {
				b.WriteString(p.text)
				continue
			}
			value, ok := v.of(*p.ref)
			switch {
			case ok:
				b.WriteString(value)
			case !p.ref.optional:
				return nil, &Missing{Node: p.ref.node, Key: p.ref.key}, nil
			default:
				unset = len(parts) == 1
			}
		}
		if !unset {
			rendered[id] = b.String()
		}
	}
	return rendered, nil, nil
}

// Evaluate returns whether each comparison holds, in order, and whether the
// condition does. A missing value follows the rule of IEEE 754's NaN: the negations
// and any.is_absent hold on it, and nothing else does. A comparison that Validate
// would refuse does not hold.
func (c Condition) Evaluate(v Values) (results []bool, holds bool) {
	holds = c.Connective == All
	for _, cmp := range c.Comparisons {
		ok := cmp.holds(v)
		results = append(results, ok)
		if c.Connective == All {
			holds = holds && ok
		} else {
			holds = holds || ok
		}
	}
	return results, holds
}

var textual = map[string]func(actual, expected string) bool{
	"text.equals":      func(actual, expected string) bool { return actual == expected },
	"text.contains":    strings.Contains,
	"text.starts_with": strings.HasPrefix,
	"text.ends_with":   strings.HasSuffix,
}

var negations = map[string]string{
	"text.does_not_equal":      "text.equals",
	"text.does_not_contain":    "text.contains",
	"text.does_not_start_with": "text.starts_with",
	"text.does_not_end_with":   "text.ends_with",
}

func (c Comparison) holds(v Values) bool {
	parts, err := parse(c.KeyPath)
	if err != nil || len(parts) != 1 || parts[0].ref == nil {
		return false
	}
	actual, present := v.of(*parts[0].ref)
	switch c.Comparison {
	case "any.is_present":
		return present
	case "any.is_absent":
		return !present
	}
	positive, negated := negations[c.Comparison]
	if !negated {
		positive = c.Comparison
	}
	test, ok := textual[positive]
	if !ok || c.Value == nil {
		return false
	}
	if !present {
		return negated
	}
	fold := cases.Fold()
	return test(fold.String(actual), fold.String(*c.Value)) != negated
}
