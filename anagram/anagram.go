package anagram

import (
	"sort"
	"strings"
)

func FindAnagramSets(words []string) map[string][]string {
	type group struct {
		first string
		set   map[string]struct{}
	}

	groups := make(map[string]*group, len(words))

	for _, w := range words {
		lw := strings.ToLower(w)
		if lw == "" {
			continue
		}
		sig := signature(lw)

		g, ok := groups[sig]
		if !ok {
			g = &group{
				first: lw,
				set:   make(map[string]struct{}),
			}
			groups[sig] = g
		}
		g.set[lw] = struct{}{}
	}

	res := make(map[string][]string)
	for _, g := range groups {
		if len(g.set) < 2 {
			continue
		}

		list := make([]string, 0, len(g.set))
		for w := range g.set {
			list = append(list, w)
		}
		sort.Strings(list)
		res[g.first] = list
	}

	return res
}

func signature(s string) string {
	r := []rune(s)
	sort.Slice(r, func(i, j int) bool { return r[i] < r[j] })
	return string(r)
}
