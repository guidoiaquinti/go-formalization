import Init.Data.BitVec.Basic

namespace GoLean.Cmd.Compile.Internal

abbrev CompileWords := List (BitVec 32)

/-- Pinned Go 1.27.0, cmd/compile/internal/bitvec/bv.go:52–62.
    The caller supplies equal logical lengths and canonical packed words. -/
def vecEqual (a b : CompileWords) : Bool := a == b

/-- Pinned bv.go:68–90. The caller supplies an in-range logical index. -/
def vecGet (words : CompileWords) (i : Nat) : Bool :=
  (words[i / 32]?.getD 0).toNat.testBit (i % 32)

def vecSet (words : CompileWords) (i : Nat) : CompileWords :=
  words.modify (i / 32) (· ||| BitVec.ofNat 32 (2 ^ (i % 32)))

def vecUnset (words : CompileWords) (i : Nat) : CompileWords :=
  words.modify (i / 32) (· &&& ~~~(BitVec.ofNat 32 (2 ^ (i % 32))))

/-- Pinned bv.go:119–135. Scan packed words in their native order. -/
def vecEmpty (words : CompileWords) : Bool := words.all (· == 0)

def vecCount (words : CompileWords) : Nat :=
  words.foldl (fun count word =>
    (List.range 32).foldl (fun n i => if word.toNat.testBit i then n + 1 else n) count) 0

/-- Pinned bv.go:181–192. Display logical bits from low to high. -/
def vecString (words : CompileWords) (size : Nat) : String :=
  "#*" ++ String.ofList ((List.range size).map (fun i => if vecGet words i then '1' else '0'))

/-- Pinned bv.go:194–196. Every allocated word is reset. -/
def vecClear (words : CompileWords) : CompileWords := words.map fun _ => 0

theorem vecEqual_same (a : CompileWords) : vecEqual a a = true := by
  simp [vecEqual]
theorem vecGet_boundary : vecGet [0, 1] 32 = true ∧ vecGet [0, 1] 31 = false := by decide
theorem vecSet_boundary : vecSet [0, 0] 32 = [0, 1] := by decide
theorem vecUnset_preserves_neighbor : vecUnset [8, 5] 32 = [8, 4] := by decide
theorem vecEmpty_nonzero : vecEmpty [0, 1] = false := rfl
theorem vecCount_two_words : vecCount [0x80000001, 7] = 5 := by decide
theorem vecString_low_first : vecString [5] 4 = "#*1010" := by decide
theorem vecClear_length (a : CompileWords) : (vecClear a).length = a.length := by
  simp [vecClear]

end GoLean.Cmd.Compile.Internal
