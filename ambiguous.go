package main

import (
	"fmt"
	"sort"
)

type Input struct {
	Pairs [][]string `json:"pairs"`
}

// Ambiguous finds legacy product IDs that map to more than one target ID after a migration.
func Ambiguous(in Input) (map[string][]string, error) {
	var zero map[string][]string
	links := map[string]map[string]bool{}
	for _, p := range in.Pairs {
		if len(p) != 2 || p[0] == "" || p[1] == "" {
			return zero, fmt.Errorf("invalid mapping row")
		}
		if links[p[0]] == nil {
			links[p[0]] = map[string]bool{}
		}
		links[p[0]][p[1]] = true
	}
	bad := map[string][]string{}
	for old, ids := range links {
		if len(ids) < 2 {
			continue
		}
		for id := range ids {
			bad[old] = append(bad[old], id)
		}
		sort.Strings(bad[old])
	}
	return bad, nil
}
