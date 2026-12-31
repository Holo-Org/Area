package workflow

import "strings"

// Code says which rule a rejection comes from. Clients choose their wording from
// it, so a code is never reused.
type Code string

const (
	UnknownComponent   Code = "unknown_component"
	UnknownParameter   Code = "unknown_parameter"
	DuplicateParameter Code = "duplicate_parameter"
	LabelRequired      Code = "label_required"
	NameRequired       Code = "name_required"
	NameTooLong        Code = "name_too_long"
	InvalidCharacter   Code = "invalid_character"
	InvalidKeyPath     Code = "invalid_key_path"
	KeyPathNotAccepted Code = "key_path_not_accepted"
	NotUpstream        Code = "not_upstream"
	UnknownKey         Code = "unknown_key"
	KindMismatch       Code = "kind_mismatch"
	OptionalNotAllowed Code = "optional_not_allowed"
	ComparisonCount    Code = "comparison_count"
	UnknownConnective  Code = "unknown_connective"
	LeftSide           Code = "left_side"
	UnknownComparison  Code = "unknown_comparison"
	ComparisonKind     Code = "comparison_kind"
	ValueRequired      Code = "value_required"
	ValueNotAllowed    Code = "value_not_allowed"
	EmptyValue         Code = "empty_value"
	BothBranchesEmpty  Code = "both_branches_empty"
	NoReaction         Code = "no_reaction"
	TooManyNodes       Code = "too_many_nodes"
	SettingRefused     Code = "setting_refused"
	ParameterRequired  Code = "parameter_required"
)

// Codes returns every Code.
func Codes() []Code {
	return []Code{
		NameRequired, NameTooLong, InvalidCharacter,
		UnknownComponent, UnknownParameter, DuplicateParameter, LabelRequired,
		InvalidKeyPath, KeyPathNotAccepted, NotUpstream, UnknownKey, KindMismatch, OptionalNotAllowed,
		ComparisonCount, UnknownConnective, LeftSide, UnknownComparison, ComparisonKind,
		ValueRequired, ValueNotAllowed, EmptyValue,
		BothBranchesEmpty, NoReaction, TooManyNodes,
		SettingRefused, ParameterRequired,
	}
}

// Error is one rejection. Path says where, relative to the workflow: "trigger",
// "reactions[1]", "then[0]", "else[2]" or "condition", followed by a dot and a
// parameter identifier, or by "comparisons[i]" for a comparison. It is "workflow"
// for a rule about the workflow as a whole, and "name" for one about its name.
type Error struct {
	Code    Code
	Path    string
	Message string
}

func (e Error) Error() string { return e.Path + ": " + e.Message }

// Errors is every rejection of one workflow, in the order of its nodes.
type Errors []Error

func (e Errors) Error() string {
	lines := make([]string, len(e))
	for i, err := range e {
		lines[i] = err.Error()
	}
	return strings.Join(lines, "; ")
}
