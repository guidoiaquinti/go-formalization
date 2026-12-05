namespace GoLean.Reflect.RangeNum

def narrowedBound (width : Nat) (signed : Bool) (n : Int) : Nat :=
  let word := BitVec.ofInt width n
  if signed then word.toInt.toNat else word.toNat

/-- Go 1.27.0, src/reflect/iter.go:11–27. The loop bound is first
narrowed to the actual iteration type. A named target affects the
yielded descriptor, and a false callback ends the prefix. -/
def rangeNum (width : Nat) (signed : Bool) (n : Int) (budget builtin target : Nat)
    (named : Bool) : List (Nat × Nat) :=
  let count := min (narrowedBound width signed n) (budget + 1)
  let descriptor := if named then target else builtin
  (List.range count).map fun i => (descriptor, i)

theorem rangeNum_count (width : Nat) (signed : Bool) (n : Int) (budget builtin target : Nat)
    (named : Bool) :
    (rangeNum width signed n budget builtin target named).length =
      min (narrowedBound width signed n) (budget + 1) := by
  simp [rangeNum]

theorem rangeNum_modular_bound (width : Nat) (signed : Bool) (n : Int)
    (budget builtin target : Nat) (named : Bool) :
    (rangeNum width signed n budget builtin target named).length =
      min (if signed then (n.bmod (2 ^ width)).toNat else (n % (2 ^ width : Nat)).toNat)
        (budget + 1) := by
  rw [rangeNum_count]
  simp [narrowedBound]

theorem rangeNum_named (width : Nat) (signed : Bool) (n : Int) (budget builtin target : Nat) :
    rangeNum width signed n budget builtin target true =
      (List.range (min (narrowedBound width signed n) (budget + 1))).map
        (fun i => (target, i)) := rfl

theorem rangeNum_builtin (width : Nat) (signed : Bool) (n : Int) (budget builtin target : Nat) :
    rangeNum width signed n budget builtin target false =
      (List.range (min (narrowedBound width signed n) (budget + 1))).map
        (fun i => (builtin, i)) := rfl

theorem rangeNum_narrowing (budget builtin target : Nat) :
    rangeNum 8 true 128 budget builtin target false = [] ∧
    rangeNum 8 false 256 budget builtin target false = [] ∧
    rangeNum 8 false 257 budget builtin target true = [(target, 0)] := by
  cases budget <;> exact ⟨rfl, rfl, rfl⟩

end GoLean.Reflect.RangeNum
