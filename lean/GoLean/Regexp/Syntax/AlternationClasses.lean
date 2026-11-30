import GoLean.Regexp.Syntax.ClassExpansion
import GoLean.Regexp.Syntax.ClassMatch

namespace GoLean.Regexp.Syntax.AlternationClasses

open ClassExpansion (cleanClass appendLiteral)

structure Expression where
  op : Nat
  flags : Nat
  runes : List Nat
  deriving Inhabited

private def pairs : List Nat → List RuneRange
  | a :: b :: rest => (a,b) :: pairs rest
  | _ => []

private def unpack (stored : List RuneRange) : List Nat :=
  stored.flatMap fun (lo, hi) => [lo,hi]

structure Cleaned where
  expression : Expression
  origin : Nat

/-- Go 1.27.0 regexp/syntax/parse.go:523. Origin encodes old, nil,
inline or newly allocated heap storage. -/
def cleanAlt (node : Expression) (capacity : Nat) : Cleaned :=
  if node.op != 4 then ⟨node, 0⟩
  else
    let runes := unpack (cleanClass (pairs node.runes)).1
    if runes == [0,0x10ffff] then ⟨{ node with op := 6, runes := [] }, 1⟩
    else if runes == [0,9,11,0x10ffff] then ⟨{ node with op := 5, runes := [] }, 1⟩
    else
      ⟨{ node with runes }, if capacity - runes.length ≤ 100 then 0
        else if runes.length ≤ 2 then 2 else 3⟩

private def asExpr (node : Expression) : ClassExpr :=
  ⟨BitVec.ofNat 8 node.op, node.runes.map Int.ofNat⟩

private def visible (node : Expression) : ClassStore := ⟨pairs node.runes, [], false⟩

/-- Go 1.27.0 regexp/syntax/parse.go:1345. The destination operator is
at least as general as the source. Rune slices are projected to their values. -/
def mergeCharClass (dst src : Expression) : Expression :=
  let fold (node : Expression) := node.flags.testBit 0
  let rune (node : Expression) := node.runes.head?.getD 0
  match dst.op with
  | 5 => if (matchRune (some (asExpr src)) 10).getD false then { dst with op := 6 } else dst
  | 4 =>
    let merged := if src.op == 3 then appendLiteral (visible dst) (rune src) (fold src)
      else appendClass (visible dst) (pairs src.runes)
    { dst with runes := unpack merged.visible }
  | 3 =>
    if rune src == rune dst && src.flags == dst.flags then dst
    else
      let start := appendLiteral ⟨[],[],false⟩ (rune dst) (fold dst)
      let merged := appendLiteral start (rune src) (fold src)
      { dst with op := 4, runes := unpack merged.visible }
  | _ => dst

abbrev Stack := List (Nat × Expression)

structure Swap where
  swapped : Bool
  freed : Nat
  stack : Stack

/-- Go 1.27.0 regexp/syntax/parse.go:1375. The numeric identities
distinguish an in-place merge from a simple stack swap. -/
def swapVerticalBar (stack : Stack) : Swap :=
  match stack.reverse with
  | top :: bar :: rest =>
    if bar.2.op != 129 then ⟨false,0,stack⟩
    else
      match rest with
      | [] => ⟨true, 0, [top,bar]⟩
      | below :: tail =>
        let isClass (node : Expression) := (isCharClass (some (asExpr node))).getD false
        if isClass top.2 && isClass below.2 then
          let (dst, src) := if top.2.op > below.2.op then (top,below) else (below,top)
          ⟨true, src.1, tail.reverse ++ [(dst.1, mergeCharClass dst.2 src.2),bar]⟩
        else
          let cleaned := cleanAlt below.2 below.2.runes.length
          ⟨true, 0, tail.reverse ++ [(below.1,cleaned.expression),top,bar]⟩
  | _ => ⟨false,0,stack⟩

theorem cleanAlt_full (flags capacity : Nat) :
    (cleanAlt ⟨4,flags,[0,0x10ffff]⟩ capacity).expression.op = 6 := by
  simp [cleanAlt, pairs, unpack, cleanClass]

theorem mergeCharClass_any (flags : Nat) (runes : List Nat) (src : Expression) :
    mergeCharClass ⟨6,flags,runes⟩ src = ⟨6,flags,runes⟩ := rfl

theorem swapVerticalBar_empty : (swapVerticalBar []).swapped = false := rfl

end GoLean.Regexp.Syntax.AlternationClasses
