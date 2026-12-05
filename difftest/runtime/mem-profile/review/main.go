package main

import (
	"fmt"
	"log"
	"os"
	"os/exec"
	"runtime"
)

const reviewSize = 8192

type reviewAllocation [reviewSize]byte

var escaped *reviewAllocation

//go:noinline
func partiallyLiveSite() *reviewAllocation {
	var retained *reviewAllocation
	for i := range 3 {
		escaped = new(reviewAllocation)
		if i == 0 {
			retained = escaped
		}
	}
	escaped = nil
	return retained
}

//go:noinline
func reclaimedSite() {
	escaped = new(reviewAllocation)
	escaped = nil
}

func checkSite(records []runtime.MemProfileRecord, name string, alloc, free int64, want bool) error {
	found := 0
	for _, record := range records {
		frames := runtime.CallersFrames(record.Stack())
		for {
			f, more := frames.Next()
			if f.Function == name {
				found++
				if record.AllocObjects != alloc || record.FreeObjects != free ||
					record.AllocBytes != alloc*reviewSize || record.FreeBytes != free*reviewSize {
					return fmt.Errorf("%s counters: got %+v", name, record)
				}
				break
			}
			if !more {
				break
			}
		}
	}
	if want && found != 1 || !want && found != 0 {
		return fmt.Errorf("%s matched %d records, expected presence %t", name, found, want)
	}
	return nil
}

func replay() error {
	if runtime.MemProfileRate != 1 {
		return fmt.Errorf("review requires allocation sampling at rate 1")
	}
	var windows [2][2][256]runtime.MemProfileRecord
	marker := runtime.MemProfileRecord{AllocBytes: -17, AllocObjects: -31}
	marker.Stack0[31] = 77
	for i := range windows {
		for j := range windows[i] {
			for k := range windows[i][j] {
				windows[i][j][k] = marker
			}
		}
	}
	retained := partiallyLiveSite()
	reclaimedSite()
	for range 3 {
		runtime.GC()
	}
	for i, all := range []bool{false, true} {
		n, ok := runtime.MemProfile(nil, all)
		if ok || n < 1 || n+1 >= len(windows[i][0]) {
			return fmt.Errorf("all=%t nil count: %d/%t", all, n, ok)
		}
		short, exact := &windows[i][0], &windows[i][1]
		if got, fit := runtime.MemProfile(short[1:n], all); got != n || fit {
			return fmt.Errorf("all=%t short slice count: %d/%t, want %d/false", all, got, fit, n)
		}
		if got, fit := runtime.MemProfile(exact[1:n+1], all); got != n || !fit {
			return fmt.Errorf("all=%t exact slice count: %d/%t, want %d/true", all, got, fit, n)
		}
		for j := range short {
			if short[j] != marker {
				return fmt.Errorf("all=%t short slice changed slot %d", all, j)
			}
			if (j == 0 || j > n) && exact[j] != marker {
				return fmt.Errorf("all=%t exact slice changed outside slot %d", all, j)
			}
			if j > 0 && j <= n && exact[j] == marker {
				return fmt.Errorf("all=%t exact slice did not fill slot %d", all, j)
			}
		}
		if err := checkSite(exact[1:n+1], "main.partiallyLiveSite", 3, 2, true); err != nil {
			return err
		}
		if err := checkSite(exact[1:n+1], "main.reclaimedSite", 1, 1, all); err != nil {
			return err
		}
	}
	runtime.KeepAlive(retained)
	return nil
}

func main() {
	if len(os.Args) > 1 {
		if err := replay(); err != nil {
			log.Fatal(err)
		}
		return
	}
	executable, err := os.Executable()
	if err != nil {
		log.Fatal(err)
	}
	probe := exec.Command(executable, "review")
	probe.Env = []string{"GOMAXPROCS=2", "GOGC=off", "GODEBUG=memprofilerate=1,updatemaxprocs=0"}
	if output, err := probe.CombinedOutput(); err != nil {
		log.Fatalf("owned MemProfile review: %v\n%s", err, output)
	}
	fmt.Println("MemProfile kept live sites, filtered fully reclaimed sites, and respected offset slice bounds.")
}
