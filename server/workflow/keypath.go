package workflow

import (
	"errors"
	"regexp"
	"strings"
)

var (
	nodeName = regexp.MustCompile(`^(trigger|node_[0-9]+)$`)
	keyName  = regexp.MustCompile(`^[a-z][a-z0-9_]{0,63}$`)
)

type reference struct {
	node, key string
	optional  bool
}

type part struct {
	text string
	ref  *reference
}

func parse(s string) ([]part, error) {
	var parts []part
	for s != "" {
		open := strings.Index(s, "{{")
		if open < 0 {
			parts = append(parts, part{text: s})
			break
		}
		if open > 0 {
			parts = append(parts, part{text: s[:open]})
		}
		end := strings.Index(s[open:], "}}")
		if end < 0 {
			return nil, errors.New("a {{ is never closed")
		}
		ref, err := parseReference(s[open+2 : open+end])
		if err != nil {
			return nil, err
		}
		parts = append(parts, part{ref: &ref})
		s = s[open+end+2:]
	}
	return parts, nil
}

func parseReference(inner string) (reference, error) {
	inner = strings.TrimSpace(inner)
	var ref reference
	if strings.HasSuffix(inner, "?") {
		ref.optional = true
		inner = strings.TrimSuffix(inner, "?")
	}
	node, key, ok := strings.Cut(inner, ".")
	if !ok || !nodeName.MatchString(node) || !keyName.MatchString(key) {
		return reference{}, errors.New("a key path is a node and a key, such as {{ trigger.title }}")
	}
	ref.node, ref.key = node, key
	return ref, nil
}
