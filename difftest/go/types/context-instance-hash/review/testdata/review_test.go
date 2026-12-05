package types

import "testing"

func TestGoLeanReviewContextInstanceHash(t *testing.T) {
	pkg := NewPackage("review/hash", "fixture")
	n := NewNamed(NewTypeName(1, pkg, "N", nil), Typ[Int], nil)
	m := NewNamed(NewTypeName(2, pkg, "M", nil), Typ[String], nil)
	ch := NewChan(SendRecv, NewChan(RecvOnly, n))
	origin := NewMap(ch, NewPointer(m))
	ctx := NewContext()
	if got := ctx.getID(Typ[Bool]); got != 0 {
		t.Fatalf("seed ID %d, want zero", got)
	}
	wantIDs := map[Type]int{Typ[Bool]: 0, origin: 1, n: 2, m: 3}
	check := func(args []Type, want string) {
		t.Helper()
		if got := ctx.instanceHash(origin, args); got != want {
			t.Fatalf("hash %q, want %q", got, want)
		}
		if ctx.nextID != len(wantIDs) || len(ctx.originIDs) != len(wantIDs) {
			t.Fatalf("next ID %d, number of IDs %d; want %d", ctx.nextID, len(ctx.originIDs), len(wantIDs))
		}
		for typ, wantID := range wantIDs {
			if got, ok := ctx.originIDs[typ]; !ok || got != wantID {
				t.Fatalf("ID for %v = %d (%t), want %d", typ, got, ok, wantID)
			}
		}
	}
	const prefix = "1map[chan#(<-chan#2review/hash.N)]*3review/hash.M"
	check([]Type{m, n}, prefix+"[3review/hash.M,2review/hash.N]")
	check(nil, prefix)
	t.Log("2 calls passed; exact # replacement, nested allocation order, and reuse verified")
}
