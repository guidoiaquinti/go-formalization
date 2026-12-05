import GoLean.Regexp.FindAll
import GoLean.Regexp.Expansion

namespace GoLean.Regexp.ReplaceSplit

open Match (Compiled)
open FindAll (matchBytes)

private def replaceLoop (p : Compiled) (input : List Nat) (count : Nat)
    (repl : List Nat → List Int → List Nat) :
    Nat → Nat → Int → List Nat → List Nat
  | fuel+1, pos, lastEnd, dst =>
    if pos > input.length then dst ++ input.drop lastEnd.toNat else
      match FindIteration.find p input false pos count [] with
      | some (start :: stop :: captures) =>
        let dst := dst ++ matchBytes input lastEnd start
        let dst := if stop > lastEnd || start = 0 then repl dst (start :: stop :: captures) else dst
        let (_, width) := MachineMatch.readRune input pos
        let next := max (pos + max width 1) stop.toNat
        replaceLoop p input count repl fuel next stop dst
      | _ => dst ++ input.drop lastEnd.toNat
  | 0, _, lastEnd, dst => dst ++ input.drop lastEnd.toNat

/-- Go 1.27.0 src/regexp/regexp.go:582–645. Copy unmatched bytes, apply
accepted replacements in order, and advance across empty matches by a rune. -/
def replaceAll (p : Compiled) (input : List Nat) (requested available : Nat)
    (repl : List Nat → List Int → List Nat) : List Nat :=
  replaceLoop p input (min requested available) repl (input.length+1) 0 0 []

private def pairs : List Int → List (Int × Int)
  | a :: b :: rest => (a, b) :: pairs rest
  | _ => []

/-- Go 1.27.0 src/regexp/regexp.go:551–561, 650–663. Expand captures in
the replacement template, requesting submatches only for a dollar sign. -/
def replaceTemplate (p : Compiled) (input template : List Nat) (available groups : Nat)
    (names : List (List Nat)) (unicodeName : Nat → Bool) : List Nat :=
  replaceAll p input (if template.contains 36 then 2*(groups+1) else 2) available fun dst ids =>
    expand unicodeName ⟨names, pairs ids, some input, []⟩ dst template

/-- Go 1.27.0 src/regexp/regexp.go:565–568, 668–671. Append a literal. -/
def replaceLiteral (p : Compiled) (input repl : List Nat) (available : Nat) : List Nat :=
  replaceAll p input 2 available fun dst _ => dst ++ repl

/-- Go 1.27.0 src/regexp/regexp.go:575–579, 678–681. Apply a callback to
each matched substring and append its returned bytes literally. -/
def replaceFunc (p : Compiled) (input : List Nat) (available : Nat)
    (repl : List Nat → List Nat) : List Nat :=
  replaceAll p input 2 available fun dst ids => dst ++ repl (matchBytes input ids[0]! ids[1]!)

private def splitParts (input : List Nat) (limit : Int) :
    List (List Int) → Int → Int → List (List Nat) → List (List Nat)
  | ids :: rest, beg, lastStart, reversed =>
    if limit > 0 && (reversed.length : Int) ≥ limit-1 then
      (if lastStart = (input.length : Int) then reversed else input.drop beg.toNat :: reversed).reverse
    else
      let start := ids[0]!
      let stop := ids[1]!
      let reversed := if stop = 0 then reversed else matchBytes input beg start :: reversed
      splitParts input limit rest stop start reversed
  | [], beg, lastStart, reversed =>
    (if lastStart = (input.length : Int) then reversed else input.drop beg.toNat :: reversed).reverse

/-- Go 1.27.0 src/regexp/regexp.go:1291–1321. Split using successive
match boundaries, with a special case for empty input. -/
def split (p : Compiled) (expressionEmpty : Bool) (input : List Nat) (limit : Int) :
    Option (List (List Nat)) :=
  if limit = 0 then none
  else if !expressionEmpty && input.isEmpty then some [[]]
  else some (splitParts input limit (FindAll.indexes p input 2 0 limit) 0 0 [])

theorem replaceAll_short (p : Compiled) (input : List Nat) (requested available : Nat)
    (repl : List Nat → List Int → List Nat) (short : input.length < p.minimum) :
    replaceAll p input requested available repl = input := by
  simp [replaceAll, replaceLoop, FindIteration.find_short _ _ _ _ _ short]

theorem replaceTemplate_short (p : Compiled) (input template : List Nat) (available groups : Nat)
    (names : List (List Nat)) (unicodeName : Nat → Bool) (short : input.length < p.minimum) :
    replaceTemplate p input template available groups names unicodeName = input :=
  replaceAll_short _ _ _ _ _ short

theorem replaceLiteral_short (p : Compiled) (input repl : List Nat) (available : Nat)
    (short : input.length < p.minimum) : replaceLiteral p input repl available = input :=
  replaceAll_short _ _ _ _ _ short

theorem replaceFunc_short (p : Compiled) (input : List Nat) (available : Nat)
    (repl : List Nat → List Nat) (short : input.length < p.minimum) :
    replaceFunc p input available repl = input := replaceAll_short _ _ _ _ _ short

theorem split_zero (p : Compiled) (expressionEmpty : Bool) (input : List Nat) :
    split p expressionEmpty input 0 = none := by simp [split]

end GoLean.Regexp.ReplaceSplit
