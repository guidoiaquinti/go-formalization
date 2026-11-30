// Package regexpfixture provides the pinned standard-library Unicode catalog
// used as an input to regexp syntax comparisons.
package regexpfixture

import (
	"fmt"
	"maps"
	"os"
	"slices"
	"strconv"
	"strings"
	"unicode"
)

func encodeRows(table *unicode.RangeTable) string {
	if table == nil {
		return "-"
	}
	var values []string
	appendRow := func(lo, hi, stride uint32) {
		for _, n := range []uint32{lo, hi, stride} {
			values = append(values, strconv.FormatUint(uint64(n), 10))
		}
	}
	for _, r := range table.R16 {
		appendRow(uint32(r.Lo), uint32(r.Hi), uint32(r.Stride))
	}
	for _, r := range table.R32 {
		appendRow(r.Lo, r.Hi, r.Stride)
	}
	if len(values) == 0 {
		return "_"
	}
	return strings.Join(values, ",")
}

func WriteRegistry(file *os.File) ([]string, error) {
	names := map[string]bool{"Any": true, "Assigned": true, "ASCII": true}
	add := func(tag string, defs, folded map[string]*unicode.RangeTable) error {
		for _, name := range slices.Sorted(maps.Keys(defs)) {
			_, err := fmt.Fprintf(file, "%s %s %s %s\n", tag, name, encodeRows(defs[name]), encodeRows(folded[name]))
			if err != nil {
				return err
			}
			names[name] = true
		}
		return nil
	}
	if err := add("C", unicode.Categories, unicode.FoldCategory); err != nil {
		return nil, err
	}
	if err := add("S", unicode.Scripts, unicode.FoldScript); err != nil {
		return nil, err
	}
	for _, alias := range slices.Sorted(maps.Keys(unicode.CategoryAliases)) {
		_, err := fmt.Fprintf(file, "A %s %s\n", alias, unicode.CategoryAliases[alias])
		if err != nil {
			return nil, err
		}
		names[alias] = true
	}
	return slices.Sorted(maps.Keys(names)), nil
}
