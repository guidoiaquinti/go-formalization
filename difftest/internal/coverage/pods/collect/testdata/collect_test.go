package pods

import (
	"bytes"
	"fmt"
	"math/rand"
	"os"
	"reflect"
	"strconv"
	"strings"
	"testing"
)

func TestGoLeanPodsCollect(t *testing.T) {
	wire := func(s string) string {
		fields := make([]string, len(s))
		for i := range len(s) {
			fields[i] = strconv.Itoa(int(s[i]))
		}
		return strings.Join(fields, ",")
	}
	render := func(pods []Pod) string {
		t.Helper()
		if len(pods) == 0 && pods != nil {
			t.Fatal("expected nil slice when no metadata is found")
		}
		parts := make([]string, 0, len(pods))
		for _, pod := range pods {
			if pod.CounterDataFiles == nil || pod.Origins == nil || pod.ProcessIDs == nil ||
				len(pod.CounterDataFiles) != len(pod.Origins) || len(pod.Origins) != len(pod.ProcessIDs) {
				t.Fatalf("malformed pod: %+v", pod)
			}
			fields := []string{wire(pod.MetaFile)}
			for i, path := range pod.CounterDataFiles {
				fields = append(fields, fmt.Sprintf("%s:%d:%d", wire(path), pod.Origins[i], pod.ProcessIDs[i]))
			}
			parts = append(parts, strings.Join(fields, "/"))
		}
		return "[" + strings.Join(parts, ";") + "]"
	}
	var rows bytes.Buffer
	observe := func(files []string, origins []int) {
		t.Helper()
		annotated := collectPodsImpl(files, origins, false)
		unannotated := CollectPodsFromFiles(files, false)
		fmt.Fprint(&rows, len(files))
		for i, name := range files {
			fmt.Fprintf(&rows, " %d %d", origins[i], len(name))
			for j := range len(name) {
				fmt.Fprintf(&rows, " %d", name[j])
			}
		}
		fmt.Fprintf(&rows, "|%s %s\n", render(annotated), render(unannotated))
	}
	cases := [][]string{
		nil, {"d/covcounters.a.1.0"}, {"covmeta.a"}, {"covmeta."},
		{"b/covmeta.one", "a/covmeta.one", "b/covcounters.one.002.0"},
		{"covmeta.a.b", "covcounters.a.b.9223372036854775807.0", "covcounters.a.b.9223372036854775808.0"},
		{"d/covmeta.bad tag", "d/covmeta.é", "d/covcounters.é.2147483648.00", "d/covcounters.é.١.1"},
		{"z/covmeta.a", "b/covmeta.b", "z/covcounters.a.1.9", "a/covcounters.a.2.9", "c/covcounters.a.3.9"},
	}
	fixed := cases[7]
	want := []Pod{
		{MetaFile: "b/covmeta.b", CounterDataFiles: []string{}, Origins: []int{}, ProcessIDs: []int{}},
		{MetaFile: "z/covmeta.a", CounterDataFiles: []string{fixed[4], fixed[2], fixed[3]}, Origins: []int{0, 0, 1}, ProcessIDs: []int{3, 1, 2}},
	}
	if got := collectPodsImpl(fixed, []int{0, 1, 0, 1, 0}, false); !reflect.DeepEqual(got, want) {
		t.Fatalf("canonical ordering: got %+v, want %+v", got, want)
	}
	for _, files := range cases {
		origins := make([]int, len(files))
		for i := range origins {
			origins[i] = i % 3
		}
		observe(files, origins)
	}

	tags := []string{"a", "b", "a.b", "", ".", "x y", "x\ty", "é", "x\x0by"}
	pids := []string{"0", "007", "2147483648", "9223372036854775807", "9223372036854775808", "", "-1", "٣"}
	stamps := []string{"0", "0004", "", "2.3", "x", "9999999999999999999999999"}
	prefixes := []string{"", "a/", "z/", "a//b/", "./"}
	for _, seed := range []int64{17, 103, 2027} {
		random := rand.New(rand.NewSource(seed))
		for range 17000 {
			files := make([]string, random.Intn(15))
			origins := make([]int, len(files))
			for i := range files {
				prefix := prefixes[random.Intn(len(prefixes))]
				tag := tags[random.Intn(len(tags))]
				switch random.Intn(6) {
				case 0:
					files[i] = prefix + "other"
				case 1, 2:
					files[i] = prefix + "covmeta." + tag
				case 3, 4, 5:
					files[i] = prefix + "covcounters." + tag + "." + pids[random.Intn(len(pids))] + "." + stamps[random.Intn(len(stamps))]
				}
				origins[i] = random.Intn(5) - 1
			}
			observe(files, origins)
		}
	}
	if err := os.WriteFile(os.Getenv("GOLEAN_PODS_COLLECT_ROWS"), rows.Bytes(), 0600); err != nil {
		t.Fatal(err)
	}
}
