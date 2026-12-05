import GoLean.Regexp.Match
import GoLean.Regexp.Support

namespace GoLean.Regexp.Find

open Match (Compiled)

private def search (p : Compiled) (input : List Nat) (count : Nat) : Option (List Int) :=
  if input.length < p.minimum then none else
    let (found, indices) := MachineMatch.runMatch p.code p.start p.conditions p.longest input 0 count
    if found then some indices else none

private def slice (input : List Nat) (indices : List Int) : List Nat :=
  (input.drop indices[0]!.toNat).take (indices[1]! - indices[0]!).toNat

/-- Go 1.27.0 src/regexp/regexp.go:831–849, in-memory index lookup. -/
def findIndex (p : Compiled) (input : List Nat) : Option (List Int) :=
  (search p input 2).map (·.take 2)

/-- Go 1.27.0 src/regexp/regexp.go:807–814, viewed as optional matched bytes. -/
def findBytes (p : Compiled) (input : List Nat) : Option (List Nat) :=
  (findIndex p input).map (slice input)

/-- Go 1.27.0 src/regexp/regexp.go:819–827, with strings represented as bytes. -/
def findString (p : Compiled) (input : List Nat) : List Nat :=
  (findBytes p input).getD []

/-- Go 1.27.0 src/regexp/regexp.go:903–912. Add unmatched slots for
captures absent from the simplified program. -/
def findSubmatchIndex (p : Compiled) (input : List Nat) (count groups : Nat) :
    Option (List Int) :=
  regexpPad groups (search p input count)

private def capture (input : List Nat) (indices : List Int) (group : Nat) : Option (List Nat) :=
  let pair := indices.drop (2*group)
  match pair with
  | start :: _ :: _ => if start ≥ 0 then some (slice input pair) else none
  | _ => none

/-- Go 1.27.0 src/regexp/regexp.go:867–880. Preserve absent captures. -/
def findSubmatch (p : Compiled) (input : List Nat) (count groups : Nat) :
    Option (List (Option (List Nat))) :=
  (search p input count).map fun indices =>
    (List.range (groups+1)).map (capture input indices)

/-- Go 1.27.0 src/regexp/regexp.go:885–898. Absent string captures are empty. -/
def findStringSubmatch (p : Compiled) (input : List Nat) (count groups : Nat) :
    Option (List (List Nat)) :=
  (findSubmatch p input count groups).map (List.map (·.getD []))

theorem findIndex_short (p : Compiled) (input : List Nat) (h : input.length < p.minimum) :
    findIndex p input = none := by simp [findIndex, search, h]

theorem findBytes_short (p : Compiled) (input : List Nat) (h : input.length < p.minimum) :
    findBytes p input = none := by simp [findBytes, findIndex_short p input h]

theorem findString_short (p : Compiled) (input : List Nat) (h : input.length < p.minimum) :
    findString p input = [] := by simp [findString, findBytes_short p input h]

theorem findSubmatchIndex_short (p : Compiled) (input : List Nat) (count groups : Nat)
    (h : input.length < p.minimum) : findSubmatchIndex p input count groups = none := by
  simp [findSubmatchIndex, search, h, regexpPad]

theorem findSubmatch_short (p : Compiled) (input : List Nat) (count groups : Nat)
    (h : input.length < p.minimum) : findSubmatch p input count groups = none := by
  simp [findSubmatch, search, h]

theorem findStringSubmatch_short (p : Compiled) (input : List Nat) (count groups : Nat)
    (h : input.length < p.minimum) : findStringSubmatch p input count groups = none := by
  simp [findStringSubmatch, findSubmatch_short p input count groups h]

end GoLean.Regexp.Find
