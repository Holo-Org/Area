// Package catalogue holds the registry that describes every Service, Action and
// REAction of the server, and the comparisons a condition offers. Validation,
// the connectors and the public catalogue query are all written against it, and
// the identifiers it holds are part of the public API: never reused, never
// versioned, and an incompatible change gets a new one.
package catalogue

import (
	"context"
	"strings"
)

type Locale string

const (
	English Locale = "en"
	French  Locale = "fr"
)

func Locales() []Locale { return []Locale{English, French} }

// Localized is a label or a description in every locale. A declaration with a
// missing translation is refused by New.
type Localized struct{ English, French string }

// Verbatim is for a name that is not translated, such as the one of a channel.
func Verbatim(s string) Localized { return Localized{English: s, French: s} }

func (t Localized) In(l Locale) string {
	if l == French {
		return t.French
	}
	return t.English
}

func (t Localized) complete() bool {
	return strings.TrimSpace(t.English) != "" && strings.TrimSpace(t.French) != ""
}

// Kind is the type of a value a parameter takes or a node publishes.
type Kind string

const (
	Text     Kind = "text"
	LongText Kind = "long_text"
	Number   Kind = "number"
	Boolean  Kind = "boolean"
	Date     Kind = "date"
	DateTime Kind = "datetime"
	URL      Kind = "url"
	Choice   Kind = "choice"
	File     Kind = "file"
)

func Kinds() []Kind {
	return []Kind{Text, LongText, Number, Boolean, Date, DateTime, URL, Choice, File}
}

func (k Kind) Valid() bool {
	for _, v := range Kinds() {
		if k == v {
			return true
		}
	}
	return false
}

// Presence says whether a node publishes a key every time it runs.
type Presence string

const (
	Always Presence = "always"
	Maybe  Presence = "maybe"
)

func (p Presence) Valid() bool { return p == Always || p == Maybe }

// Option is one value of a choice. A declared option carries its translations;
// a looked-up one usually the same name in both.
type Option struct {
	Value string
	Label Localized
}

// LookupQuery asks for the options of a looked-up choice. Owner is the account
// whose workflow is being built: an option is offered only if that person could
// take the action themselves. Limit is at most MaxLookupLimit.
type LookupQuery struct {
	Owner  int64
	Search string
	Limit  int
}

type Lookup func(ctx context.Context, q LookupQuery) ([]Option, error)

// Check says whether owner could use these settings of an Action or a REAction
// now, without doing anything. It returns a *connectors.ParamError for a setting
// that cannot be used, and any other error when it cannot tell.
type Check func(ctx context.Context, owner int64, settings map[string]string) error

const (
	MaxLookupLimit  = 100
	MaxSearchLength = 200
)

// Param is a setting an Action or a REAction asks the owner of a workflow for.
// ID is unique within its component.
//
// A choice declares either its Options or a Lookup, and no other kind declares
// either. A destination accepts no key path, and neither does a parameter of an
// Action, which has no node before it.
type Param struct {
	ID          string
	Label       Localized
	Kind        Kind
	Required    bool
	KeyPaths    bool
	Destination bool
	Options     []Option
	Lookup      Lookup
}

// Key is a value a node may publish for the nodes after it. ID is unique within
// its component.
type Key struct {
	ID       string
	Label    Localized
	Kind     Kind
	Presence Presence
}

// Action is a kind of thing happening in a service that a workflow waits for.
// ID is the full identifier, such as "github.review_requested": the service's
// identifier, a dot, and a name that is unique among the service's Actions and
// REActions. Check, when set, runs as a workflow using it is saved.
type Action struct {
	ID          string
	Name        Localized
	Description Localized
	Params      []Param
	Keys        []Key
	Check       Check
}

// REAction is a kind of task a workflow performs in a service. Its ID and Check
// follow the rules of an Action's.
type REAction struct {
	ID          string
	Name        Localized
	Description Localized
	Params      []Param
	Keys        []Key
	Check       Check
}

// Service is an outside product AREA can watch or act in. ID is a lowercase
// identifier without a dot. Provider names who grants the connection to link,
// and is empty for a service that needs none.
type Service struct {
	ID          string
	Name        Localized
	Description Localized
	Provider    string
	Actions     []Action
	REActions   []REAction
}

// RightSide says what a comparison takes after the key path.
type RightSide string

const (
	RightNone     RightSide = "none"
	RightSameKind RightSide = "same_kind"
	RightOption   RightSide = "option"
	RightAmount   RightSide = "amount"
)

func (r RightSide) Valid() bool {
	return r == RightNone || r == RightSameKind || r == RightOption || r == RightAmount
}

// Unit is what an amount is counted in.
type Unit string

const (
	Days  Unit = "days"
	Hours Unit = "hours"
)

func (u Unit) Valid() bool { return u == Days || u == Hours }

// Comparison is one test a condition can make. Units is set only when Right is
// RightAmount.
type Comparison struct {
	ID    string
	Label Localized
	Kinds []Kind
	Right RightSide
	Units []Unit
}

func (c Comparison) AppliesTo(k Kind) bool {
	for _, v := range c.Kinds {
		if v == k {
			return true
		}
	}
	return false
}
