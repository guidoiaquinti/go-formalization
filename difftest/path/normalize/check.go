package main

import (
	"math/rand"
	"path"
	"strconv"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

func main() {
	edges := [][]string{nil, {}, {"", ""}, {"", ".", ""}, {"//", ".."},
		{"/../a//./b/..", "..", "leaf"}, {"a/", "", "/b", "../.."}, {"a/../", "../../", "/b"},
		{"\xff/\x00/../a", "C:\\b"}, {"../../../", ".", ".."}, {"a", "/b"}, {"//host//leaf//"}}
	for b := range 256 {
		leaf := string([]byte{byte(b)})
		edges = append(edges, []string{leaf}, []string{"a/" + leaf + "/..", "", leaf})
	}
	check.CompareSamples("godiff-path-normalize", edges, sample, encode, func(parts []string) string {
		first := firstPart(parts)
		return report(path.Clean(first), path.Dir(first), path.Join(parts...))
	}, func(parts []string) string {
		first := firstPart(parts)
		var present []string
		for _, part := range parts {
			if part != "" {
				present = append(present, part)
			}
		}
		var joined string
		if len(present) > 0 {
			joined = canonical(strings.Join(present, "/"))
		}
		return report(canonical(first), canonical(first[:strings.LastIndexByte(first, '/')+1]), joined)
	})
}

func firstPart(parts []string) string {
	if len(parts) == 0 {
		return ""
	}
	return parts[0]
}

func canonical(input string) string {
	rooted := strings.HasPrefix(input, "/")
	var stack []string
	for part := range strings.SplitSeq(input, "/") {
		switch part {
		case "", ".":
		case "..":
			if len(stack) > 0 && stack[len(stack)-1] != ".." {
				stack = stack[:len(stack)-1]
			} else if !rooted {
				stack = append(stack, part)
			}
		default:
			stack = append(stack, part)
		}
	}
	body := strings.Join(stack, "/")
	if rooted {
		return "/" + body
	}
	if body == "" {
		return "."
	}
	return body
}

func sample(random *rand.Rand, _ int) []string {
	atoms := []string{"", ".", "..", "..", "a", "a..", "C:", "\\", "\x00", "\xff"}
	parts := make([]string, random.Intn(7))
	for i := range parts {
		components := make([]string, random.Intn(8))
		for j := range components {
			if random.Intn(4) == 0 {
				data := make([]byte, random.Intn(9))
				random.Read(data)
				components[j] = string(data)
			} else {
				components[j] = atoms[random.Intn(len(atoms))]
			}
		}
		parts[i] = strings.Join(components, "/")
	}
	return parts
}

func encode(parts []string) string {
	row := strconv.AppendInt(nil, int64(len(parts)), 10)
	for _, part := range parts {
		row = strconv.AppendInt(append(row, ' '), int64(len(part)), 10)
		for i := range len(part) {
			row = strconv.AppendUint(append(row, ' '), uint64(part[i]), 10)
		}
	}
	return string(row)
}

func report(values ...string) string {
	for i, value := range values {
		var bytes []string
		for j := range len(value) {
			bytes = append(bytes, strconv.Itoa(int(value[j])))
		}
		values[i] = strings.Join(bytes, ",")
	}
	return strings.Join(values, "|")
}
