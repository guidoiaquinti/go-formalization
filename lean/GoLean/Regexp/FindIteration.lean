import GoLean.Regexp.Find

namespace GoLean.Regexp.FindIteration

open Match (Compiled)

/-- Go 1.27.0 src/regexp/exec.go:521–545. Use the ordinary NFA to compute
captures, with a successful zero-capture result still represented as nonnil. -/
def find (p : Compiled) (input : List Nat) (reader : Bool) (position count : Nat)
    (dst : List Int) : Option (List Int) :=
  if !reader && decide (input.length < p.minimum) then none else
    let (found, indices) := MachineMatch.runMatch p.code p.start p.conditions p.longest input position count
    if found then some (dst ++ indices) else none

/-- Go 1.27.0 src/regexp/regexp.go:856–863, with ordinary UTF-8 reader bytes. -/
def findReaderIndex (p : Compiled) (input : List Nat) : Option (List Int) :=
  (find p input true 0 2 []).map (·.take 2)

/-- Go 1.27.0 src/regexp/regexp.go:921–923. Preserve the absent match
and pad missing capture pairs in a successful match. -/
def findReaderSubmatchIndex (p : Compiled) (input : List Nat) (count groups : Nat) :
    Option (List Int) :=
  regexpPad groups (find p input true 0 count [])

private def collect (p : Compiled) (input : List Nat) (count groups : Nat) :
    Nat → Nat → Int → Int → Nat → List (List Int)
  | fuel+1, pos, previousEnd, max, receive =>
    if pos > input.length || max = 0 || receive = 0 then [] else
      match find p input false pos count [] with
      | some (start :: stop :: captures) =>
        let emptyHere := stop = (pos : Int)
        let accept := !emptyHere || start != previousEnd
        let (_, width) := MachineMatch.readRune input pos
        let next := if emptyHere then
          if width > 0 then pos+width else input.length+1
          else stop.toNat
        if accept then
          let row := (regexpPad groups (some (start :: stop :: captures))).getD []
          row :: collect p input count groups fuel next stop (if max > 0 then max-1 else max) (receive-1)
        else collect p input count groups fuel next stop max receive
      | _ => []
  | 0, _, _, _, _ => []

/-- Go 1.27.0 src/regexp/regexp.go:747–800. Model the emitted capture lists,
including stopping after the callback's requested number of yields. -/
def collectMatches (p : Compiled) (input : List Nat) (count groups : Nat) (max : Int)
    (receive : Nat) : List (List Int) :=
  collect p input count groups (2*input.length+2) 0 (-1) max receive

theorem find_short (p : Compiled) (input : List Nat) (pos count : Nat) (dst : List Int)
    (short : input.length < p.minimum) : find p input false pos count dst = none := by
  simp [find, short]

theorem findReaderIndex_impossible (p : Compiled) (input : List Nat)
    (impossible : p.conditions = 255) : findReaderIndex p input = none := by
  simp [findReaderIndex, find, impossible, MachineMatch.runMatch]

theorem findReaderSubmatchIndex_impossible (p : Compiled) (input : List Nat) (count groups : Nat)
    (impossible : p.conditions = 255) : findReaderSubmatchIndex p input count groups = none := by
  simp [findReaderSubmatchIndex, find, impossible, MachineMatch.runMatch, regexpPad]

theorem matches_zero (p : Compiled) (input : List Nat) (count groups receive : Nat) :
    collectMatches p input count groups 0 receive = [] := by
  simp [collectMatches, collect]

end GoLean.Regexp.FindIteration
