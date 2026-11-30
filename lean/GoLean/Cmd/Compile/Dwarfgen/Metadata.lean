import Lean

namespace GoLean.Cmd.Compile.Dwarfgen.Metadata

-- Go 1.27.0 cmd/compile/internal/dwarfgen/dwinl.go:372–397.
abbrev Range := Int × Int

private def showRange (r : Range) : String := s!"[{r.1},{r.2})"

def rangesContains (parents : List Range) (child : Range) : Bool × String :=
  if parents.any (fun parent => child.1 ≥ parent.1 && child.2 ≤ parent.2) then
    (true, "")
  else
    (false, "range " ++ showRange child ++ " not contained in {" ++
      String.join (parents.map (fun p => " " ++ showRange p)) ++ " }")

def rangesContainsAll (parents : List Range) : List Range → Bool × String
  | [] => (true, "")
  | child :: rest =>
    let result := rangesContains parents child
    if result.1 then rangesContainsAll parents rest else result

theorem containsSelf (r : Range) (rest : List Range) :
    rangesContains (r :: rest) r = (true, "") := by
  simp [rangesContains]

theorem containsAllFirstFailure (parents : List Range) (first : Range) (rest : List Range)
    (message : String) (h : rangesContains parents first = (false, message)) :
    rangesContainsAll parents (first :: rest) = (false, message) := by
  simp [rangesContainsAll, h]

-- Go 1.27.0 cmd/compile/internal/dwarfgen/scope.go:99–136.
-- Each entry carries its scope, stack offset and a native fixture identity.
structure Entry where
  scope : Int
  offset : Int
  identity : Nat
  deriving Inhabited

def scopeLen (entries : List Entry) : Nat := entries.length

def offsetLen (entries : List Entry) : Nat := entries.length

def scopeLess (entries : List Entry) (i j : Nat) : Bool :=
  entries[i]!.scope < entries[j]!.scope

def offsetLess (entries : List Entry) (i j : Nat) : Bool :=
  let a := entries[i]!
  let b := entries[j]!
  if a.scope != b.scope then a.scope < b.scope else a.offset < b.offset

private def exchange (entries : List Entry) (i j : Nat) : List Entry :=
  (entries.set i entries[j]!).set j entries[i]!

def scopeSwap (entries : List Entry) (i j : Nat) : List Entry := exchange entries i j

def offsetSwap (entries : List Entry) (i j : Nat) : List Entry := exchange entries i j

theorem scopeLenCons (a : Entry) (xs : List Entry) : scopeLen (a :: xs) = scopeLen xs + 1 := rfl

theorem offsetLenCons (a : Entry) (xs : List Entry) : offsetLen (a :: xs) = offsetLen xs + 1 := rfl

theorem scopeLessPair (a b : Entry) :
    scopeLess [a, b] 0 1 = decide (a.scope < b.scope) := rfl

theorem offsetLessSameScope (scope x y : Int) (i j : Nat) :
    offsetLess [⟨scope, x, i⟩, ⟨scope, y, j⟩] 0 1 = decide (x < y) := by
  simp [offsetLess]

theorem scopeSwapPair (a b : Entry) : scopeSwap [a, b] 0 1 = [b, a] := rfl

theorem offsetSwapPair (a b : Entry) : offsetSwap [a, b] 0 1 = [b, a] := rfl

end GoLean.Cmd.Compile.Dwarfgen.Metadata
