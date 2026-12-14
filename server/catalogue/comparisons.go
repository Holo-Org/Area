package catalogue

// comparisons are the ones the condition engine evaluates: the text family and
// the two that apply to every kind. The others come with the first Action that
// publishes their kind.
func comparisons() []Comparison {
	textual := []Kind{Text, LongText, URL}
	text := func(id string, en, fr string) Comparison {
		return Comparison{ID: "text." + id, Label: Localized{English: en, French: fr}, Kinds: textual, Right: RightSameKind}
	}
	every := func(id string, en, fr string) Comparison {
		return Comparison{ID: "any." + id, Label: Localized{English: en, French: fr}, Kinds: Kinds(), Right: RightNone}
	}
	return []Comparison{
		text("equals", "equals", "est égal à"),
		text("does_not_equal", "does not equal", "n'est pas égal à"),
		text("contains", "contains", "contient"),
		text("does_not_contain", "does not contain", "ne contient pas"),
		text("starts_with", "starts with", "commence par"),
		text("does_not_start_with", "does not start with", "ne commence pas par"),
		text("ends_with", "ends with", "se termine par"),
		text("does_not_end_with", "does not end with", "ne se termine pas par"),
		every("is_present", "is present", "est présent"),
		every("is_absent", "is absent", "est absent"),
	}
}
