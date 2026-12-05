import GoLean.Regexp.Inputs
import GoLean.Strconv.CanBackquote
import GoLean.Strconv.QuoteString

namespace GoLean.Regexp.OnePassSupport

private def pairs : List Int → List (Int × Int)
  | low :: high :: rest => (low, high) :: pairs rest
  | _ => []

private def merge (leftPC rightPC : Nat) :
    Nat → List (Int × Int) → List (Int × Int) → Option Int → Option (List Int × List Nat)
  | 0, _, _, _ => some ([], [])
  | fuel + 1, left, right, previous => do
    let chooseLeft := match left.head?, right.head? with
      | some l, some r => decide (l.1 ≤ r.1)
      | some _, none => true
      | _, _ => false
    let selected := if chooseLeft then left else right
    match selected with
    | [] => return ([], [])
    | (low, high) :: rest =>
      if previous.any (low ≤ ·) then none else
        let (runes, targets) ←
          if chooseLeft then merge leftPC rightPC fuel rest right (some high)
          else merge leftPC rightPC fuel left rest (some high)
        return (low :: high :: runes, (if chooseLeft then leftPC else rightPC) :: targets)

/-- Go 1.27.0 src/regexp/onepass.go:158–205. Merge sorted rune pairs
with one target per interval. Intersecting sets use the failure
sentinel, while odd input lengths panic. -/
def mergeRuneSets (left right : List Int) (leftPC rightPC : Nat) :
    Except Unit (List Int × List Nat) :=
  if left.length % 2 ≠ 0 || right.length % 2 ≠ 0 then .error ()
  else
    let merged := merge leftPC rightPC (left.length + right.length + 1) (pairs left) (pairs right) none
    .ok (merged.getD ([], [0xffffffff]))

theorem mergeRuneSets_empty (leftPC rightPC : Nat) :
    mergeRuneSets [] [] leftPC rightPC = .ok ([], []) := rfl

structure Machine where
  inputs : Inputs.State
  captures : List Int

/-- Go 1.27.0 src/regexp/exec.go:383–389. Return a staged pool
entry or allocate a fresh machine with zero-valued state. -/
def newOnePassMachine (pooled : Option Machine) : Bool × Machine :=
  (pooled.isSome, pooled.getD ⟨⟨-1, 0, 0, 0, false⟩, []⟩)

theorem newOnePassMachine_hit (m : Machine) : newOnePassMachine (some m) = (true, m) := rfl

/-- Go 1.27.0 src/regexp/exec.go:391–394. Clear the active input
before making the same machine available for reuse. -/
def freeOnePassMachine (m : Machine) : Machine := {m with inputs := Inputs.clear m.inputs}

theorem freeOnePassMachine_captures (m : Machine) :
    (freeOnePassMachine m).captures = m.captures := rfl

private def rawBytes (input : List Nat) : ByteArray :=
  ByteArray.mk (input.map UInt8.ofNat).toArray

/-- Go 1.27.0 src/regexp/regexp.go:328–333. Use a raw string literal
when permitted by strconv, or delegate to the interpreted form. -/
def quote (input : List Nat) : List Nat :=
  if GoLean.Strconv.canBackquote (rawBytes input) then [96] ++ input ++ [96]
  else GoLean.Strconv.QuoteString.quote input

theorem quote_empty : quote [] = [96,96] := by decide

end GoLean.Regexp.OnePassSupport
