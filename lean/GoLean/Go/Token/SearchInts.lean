namespace GoLean.Go.Token

private def upperBound (values : Array Int) (target : Int) :
    Nat → Nat → Nat → Nat
  | 0, lo, _ => lo
  | fuel + 1, lo, hi =>
    if lo < hi then
      let mid := (lo + hi) / 2
      if values[mid]! ≤ target then upperBound values target fuel (mid + 1) hi
      else upperBound values target fuel lo mid
    else lo

/-- Go 1.27.0 src/go/token/position.go:608–628.
The natural midpoint equals the unsigned half-sum of Go's indices. -/
def searchInts (values : Array Int) (target : Int) : Int :=
  Int.ofNat (upperBound values target (values.size + 1) 0 values.size) - 1

theorem searchInts_empty (target : Int) : searchInts #[] target = -1 := rfl
theorem searchInts_highestDuplicate : searchInts #[-1, 0, 0, 4] 0 = 2 := rfl

end GoLean.Go.Token
