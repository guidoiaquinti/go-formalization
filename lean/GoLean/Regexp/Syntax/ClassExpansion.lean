import GoLean.Regexp.Syntax.RangeClass
import GoLean.Strings.EqualFold

namespace GoLean.Regexp.Syntax.ClassExpansion

/-- sorts pairs using the comparator in Go 1.27.0 parse.go and merges the
visible prefix. The overwritten slice retains the sorted suffix. -/
def cleanClass (input : List RuneRange) : List RuneRange × List RuneRange :=
  let sorted := input.mergeSort fun a b =>
    a.1 < b.1 || (a.1 == b.1 && a.2 ≥ b.2)
  let merged := (sorted.foldl (fun acc next =>
    match acc with
    | [] => [next]
    | top :: rest =>
      if next.1 ≤ top.2 + 1 then (top.1, max top.2 next.2) :: rest
      else next :: acc) []).reverse
  (merged, merged ++ sorted.drop merged.length)

private def appendMembers (start : Nat) : Nat → Nat → ClassStore → ClassStore
  | 0, _, store => store
  | fuel + 1, current, store =>
    if current == start then store
    else appendMembers start fuel (GoLean.Strings.equalFoldSuccessor current)
      (appendRange store (current, current))

/-- Go 1.27.0 parse.go:2020. The pinned fold cycles contain at most four members. -/
def appendFoldedRange (store : ClassStore) (r : RuneRange) : ClassStore :=
  let (lo, hi) := r
  let minFold := 0x41
  let maxFold := 0x1e943
  if (lo ≤ minFold && hi ≥ maxFold) || hi < minFold || lo > maxFold then
    appendRange store r
  else
    let expanded := if lo < minFold then appendRange store (lo, minFold - 1) else store
    let expanded := if hi > maxFold then appendRange expanded (maxFold + 1, hi) else expanded
    let start := max lo minFold
    let count := min hi maxFold + 1 - start
    (List.range count).foldl (fun current i =>
      let rune := start + i
      appendMembers rune 3 (GoLean.Strings.equalFoldSuccessor rune) (appendRange current (rune, rune))) expanded

def appendLiteral (store : ClassStore) (rune : Nat) (fold : Bool) : ClassStore :=
  if fold then appendFoldedRange store (rune, rune) else appendRange store (rune, rune)

def appendFoldedClass (store : ClassStore) (input : List RuneRange) : ClassStore :=
  input.foldl appendFoldedRange store

structure Row where
  lo : Nat
  hi : Nat
  stride : Nat

private def rangesForRow (row : Row) : List RuneRange :=
  if row.stride == 1 then [(row.lo, row.hi)]
  else (List.range ((row.hi - row.lo) / row.stride + 1)).map fun i =>
    let rune := row.lo + i * row.stride
    (rune, rune)

def appendTable (store : ClassStore) (table : List Row) : ClassStore :=
  appendClass store (table.flatMap rangesForRow)

def appendNegatedTable (store : ClassStore) (table : List Row) : ClassStore :=
  appendNegatedClass store (table.flatMap rangesForRow)

theorem cleanClass_empty : cleanClass [] = ([], []) := by simp [cleanClass]

theorem appendFoldedRange_full (store : ClassStore) :
    appendFoldedRange store (0, 0x10ffff) = appendRange store (0, 0x10ffff) := rfl

theorem appendLiteral_unfolded (store : ClassStore) (rune : Nat) :
    appendLiteral store rune false = appendRange store (rune, rune) := rfl

theorem appendFoldedClass_empty (store : ClassStore) : appendFoldedClass store [] = store := rfl

theorem appendTable_empty (store : ClassStore) : appendTable store [] = store := rfl

theorem appendNegatedTable_empty (store : ClassStore) :
    appendNegatedTable store [] = appendRange store (0, 0x10ffff) := rfl

end GoLean.Regexp.Syntax.ClassExpansion
