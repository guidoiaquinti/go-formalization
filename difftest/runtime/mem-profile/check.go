package main

import (
	"fmt"
	"log"
	"os"
	"os/exec"
	"runtime"
	"slices"
	"strconv"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

const capacity = 256
const allocationSize = 4096

type allocation [allocationSize]byte

//go:noinline
func allocateRetained() *allocation { return new(allocation) }

//go:noinline
func allocateReleased() *allocation { return new(allocation) }

var escaped *allocation

type snapshot struct {
	size  int
	all   bool
	n     int
	ok    bool
	slots [capacity + 1]runtime.MemProfileRecord
}

func (s *snapshot) capture(marker runtime.MemProfileRecord) {
	for i := range s.slots {
		s.slots[i] = marker
	}
	s.n, s.ok = runtime.MemProfile(s.slots[:s.size], s.all)
}

func containsFrame(record *runtime.MemProfileRecord, name string) bool {
	frames := runtime.CallersFrames(record.Stack())
	for {
		frame, more := frames.Next()
		if frame.Function == name {
			return true
		}
		if !more {
			return false
		}
	}
}

func siteWords(profile []runtime.MemProfileRecord) []string {
	result := make([]string, len(profile))
	for i, site := range profile {
		var fields strings.Builder
		fmt.Fprintf(&fields, "%d,%d,%d,%d", site.AllocBytes, site.FreeBytes, site.AllocObjects, site.FreeObjects)
		var digits [20]byte
		for _, pc := range site.Stack0 {
			fields.WriteByte(',')
			fields.Write(strconv.AppendUint(digits[:0], uint64(pc), 10))
		}
		result[i] = fields.String()
	}
	slices.Sort(result)
	return result
}

func verifySites(records []runtime.MemProfileRecord, all bool) error {
	var retained, released bool
	for _, r := range records {
		if containsFrame(&r, "main.allocateRetained") {
			retained = retained || r.AllocObjects == 1 && r.FreeObjects == 0 &&
				r.AllocBytes == allocationSize && r.FreeBytes == 0
		}
		if containsFrame(&r, "main.allocateReleased") {
			released = released || r.AllocObjects == 1 && r.FreeObjects == 1 &&
				r.AllocBytes == allocationSize && r.FreeBytes == r.AllocBytes
		}
	}
	if !retained || released != all {
		return fmt.Errorf("inuseZero=%t: retained site seen=%t, fully released site seen=%t", all, retained, released)
	}
	return nil
}

func observe() error {
	if runtime.MemProfileRate != 1 {
		return fmt.Errorf("owned subprocess did not start at the expected sampling rate")
	}
	defer func() { runtime.MemProfileRate = 0 }()
	// Prepare acquisition storage before settling the memory-profile cycles.
	var reads [12]snapshot
	marker := runtime.MemProfileRecord{AllocBytes: -17, FreeBytes: -19, AllocObjects: -23, FreeObjects: -29}
	live := allocateRetained()
	live[0] = 1
	escaped = allocateReleased()
	escaped[0] = 1
	escaped = nil

	for range 3 {
		runtime.GC()
	}
	nilAll, okAll := runtime.MemProfile(nil, true)
	nilLive, okLive := runtime.MemProfile(nil, false)
	if okAll || okLive || nilAll <= nilLive || nilLive <= 0 || nilAll >= capacity {
		return fmt.Errorf("unexpected nil counts all=%d/%t live=%d/%t", nilAll, okAll, nilLive, okLive)
	}
	for i, flag := range []bool{true, false} {
		n := []int{nilAll, nilLive}[i]
		for j, size := range []int{capacity, 0, 1, n - 1, n, n + 1} {
			r := &reads[6*i+j]
			r.size, r.all = size, flag
			r.capture(marker)
		}
	}
	runtime.KeepAlive(live)

	all, liveOnly := &reads[0], &reads[6]
	if !all.ok || !liveOnly.ok || all.n != nilAll || liveOnly.n != nilLive {
		return fmt.Errorf("settled profile changed between count and capture")
	}
	expectedLive := make(map[runtime.MemProfileRecord]int)
	for _, site := range all.slots[:all.n] {
		if site.AllocObjects != site.FreeObjects {
			expectedLive[site]++
		}
	}
	for _, site := range liveOnly.slots[:liveOnly.n] {
		if expectedLive[site] <= 0 {
			return fmt.Errorf("live profile had a site absent from the expected multiset")
		}
		expectedLive[site]--
	}
	for _, left := range expectedLive {
		if left != 0 {
			return fmt.Errorf("live profile omitted a retained site")
		}
	}
	allWords := strings.Join(siteWords(all.slots[:all.n]), " ")
	liveWords := strings.Join(siteWords(liveOnly.slots[:liveOnly.n]), " ")
	for i := range reads {
		r := &reads[i]
		count, wantWords := nilLive, liveWords
		if r.all {
			count, wantWords = nilAll, allWords
		}
		if r.n != count || r.ok != (count <= r.size) {
			return fmt.Errorf("all=%t size=%d: count %d ok=%t, want count %d", r.all, r.size, r.n, r.ok, count)
		}
		copied := 0
		observed := ""
		if r.ok {
			copied = r.n
			if err := verifySites(r.slots[:copied], r.all); err != nil {
				return err
			}
			observed = " " + strings.Join(siteWords(r.slots[:copied]), " ")
			if observed != " "+wantWords {
				return fmt.Errorf("all=%t size=%d: full profile record multiset changed during capture", r.all, r.size)
			}
		}
		for _, record := range r.slots[copied:] {
			if record != marker {
				return fmt.Errorf("all=%t,size=%d overwrote an unwritten slot", r.all, r.size)
			}
		}
		fmt.Printf("%t %d %s|%d %t%s\n", r.all, r.size, allWords, count, r.ok, observed)
	}
	return nil
}

func run() error {
	exe, err := os.Executable()
	if err != nil {
		return err
	}
	cmd := exec.Command(exe, "observe")
	cmd.Env = []string{"GOMAXPROCS=2", "GOGC=off", "GODEBUG=memprofilerate=1,updatemaxprocs=0"}
	var diagnostic strings.Builder
	cmd.Stderr = &diagnostic
	raw, err := cmd.Output()
	if err != nil {
		return fmt.Errorf("owned memory profile probe: %w: %s", err, strings.TrimSpace(diagnostic.String()))
	}
	var input strings.Builder
	var wants []string
	for line := range strings.SplitSeq(strings.TrimSuffix(string(raw), "\n"), "\n") {
		row, want, ok := strings.Cut(line, "|")
		if !ok {
			return fmt.Errorf("malformed owned fixture %q", line)
		}
		fmt.Fprintln(&input, row)
		wants = append(wants, want)
	}
	for i, got := range check.LeanRows("godiff-runtime-mem-profile", len(wants), strings.NewReader(input.String())) {
		if got != wants[i] {
			return fmt.Errorf("row %d: Lean = %q, want %q", i, got, wants[i])
		}
	}
	fmt.Printf("Go and Lean agree on %d settled memory profile snapshots.\n", len(wants))
	return nil
}

func main() {
	var err error
	if len(os.Args) > 1 {
		err = observe()
	} else {
		err = run()
	}
	if err != nil {
		log.Fatal(err)
	}
}
