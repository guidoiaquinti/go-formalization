import GoLean.Regexp.MachineState
import GoLean.Regexp.Syntax.ProgramWalk
import GoLean.Unicode.Utf8.DecodeRune
import GoLean.Unicode.Utf8.DecodeLastRune

namespace GoLean.Regexp.MachineMatch

open Syntax.ProgramWalk (Inst matchRune)

structure Entry where
  pc : Nat
  caps : Option (List Int)

abbrev Queue := List Entry

private def instructionAt (code : Array Inst) (pc : Nat) : Inst := code[pc]!

private def addPaths (code : Array Inst) (position left right : Int) :
    Nat → Queue → Nat → List Int → Queue
  | 0, q, _, _ => q
  | fuel+1, q, pc, captures =>
    if pc = 0 || q.any (fun e => e.pc == pc) then q
    else
      let i := instructionAt code pc
      let q := q ++ [⟨pc, none⟩]
      match i.op with
      | 0 | 1 =>
        let q := addPaths code position left right fuel q i.out captures
        addPaths code position left right fuel q i.arg captures
      | 2 =>
        addPaths code position left right fuel q i.out
          (if i.arg < captures.length then captures.set i.arg position else captures)
      | 3 =>
        if lazyFlagMatch left right (BitVec.ofNat 8 i.arg) then
          addPaths code position left right fuel q i.out captures
        else q
      | 6 => addPaths code position left right fuel q i.out captures
      | 4 | 7 | 8 | 9 | 10 => q.set (q.length-1) ⟨pc, some captures⟩
      | _ => q

/-- Go 1.27.0 src/regexp/exec.go:317–374. Preserve insertion order and
capture values while following epsilon paths and suppressing revisits. -/
def add (code : Array Inst) (q : Queue) (pc : Nat) (position left right : Int)
    (captures : List Int) : Queue :=
  addPaths code position left right (code.size+1) q pc captures

theorem add_zero (code : Array Inst) (q : Queue) (position left right : Int) (caps : List Int) :
    add code q 0 position left right caps = q := by simp [add, addPaths]

structure Result where
  matched : Bool
  caps : List Int
  next : Queue

private def advanceThreads (code : Array Inst) (longest : Bool)
    (position nextPosition rune nextRune : Int) : Queue → Result → Result
  | [], result => result
  | entry::rest, result =>
    match entry.caps with
    | none => advanceThreads code longest position nextPosition rune nextRune rest result
    | some captures =>
      if longest && result.matched && !captures.isEmpty &&
          result.caps.headD (-1) < captures.headD (-1) then
        advanceThreads code longest position nextPosition rune nextRune rest result
      else
        let i := instructionAt code entry.pc
        if i.op = 4 then
          let caps := if !captures.isEmpty &&
              (!longest || !result.matched || result.caps[1]?.getD (-1) < position) then
            captures.set 1 position else result.caps
          let next := {result with matched := true, caps := caps}
          if longest then advanceThreads code longest position nextPosition rune nextRune rest next
          else next
        else
          let accepted := if i.op = 7 then matchRune i rune
            else if i.op = 8 then i.runes[0]! == rune
            else i.op = 9 || (i.op = 10 && rune != 10)
          let next := if accepted then add code result.next i.out nextPosition rune nextRune captures
            else result.next
          advanceThreads code longest position nextPosition rune nextRune rest {result with next := next}

/-- Go 1.27.0 src/regexp/exec.go:260–313. Advance the ready threads in
priority order and update a match under the selected search policy. -/
def step (code : Array Inst) (longest : Bool)
    (position nextPosition rune nextRune : Int) (q : Queue) (previous : Result) : Result :=
  advanceThreads code longest position nextPosition rune nextRune q previous

theorem step_empty (code : Array Inst) (longest : Bool)
    (position nextPosition rune nextRune : Int) (previous : Result) :
    step code longest position nextPosition rune nextRune [] previous = previous := rfl

def readRune (text : List Nat) (position : Nat) : Int × Nat :=
  if text.length ≤ position then (-1, 0)
  else
    let (rune, width) := GoLean.Unicode.Utf8.decodeRune (text.drop position)
    (rune, width)

def previousRune (text : List Nat) (position : Nat) : Int :=
  if position = 0 then -1
  else (GoLean.Unicode.Utf8.decodeLastRune (text.take position)).1

private def matchLoop (code : Array Inst) (start conditions : Nat) (longest : Bool)
    (text : List Nat) : Nat → Nat → Int → Queue → Bool → List Int → Bool × List Int
  | 0, _, _, _, matched, caps => (matched, caps)
  | fuel+1, position, previous, q, matched, caps =>
    if q.isEmpty && ((conditions.testBit 2 && position ≠ 0) || matched) then (matched, caps)
    else
      let (rune, width) := readRune text position
      let (nextRune, _) := readRune text (position+width)
      let caps := if !matched then caps.set 0 position else caps
      let q := if !matched then add code q start position previous rune caps else q
      let result := step code longest position (position+width : Nat) rune nextRune q
        ⟨matched, caps, []⟩
      if width = 0 || (caps.isEmpty && result.matched) then (result.matched, result.caps)
      else matchLoop code start conditions longest text fuel (position+width) rune
        result.next result.matched result.caps

/-- Go 1.27.0 src/regexp/exec.go:175–244, on in-memory input with the
optional literal-prefix acceleration disabled. Observe the match and captures. -/
def runMatch (code : Array Inst) (start conditions : Nat) (longest : Bool)
    (text : List Nat) (position count : Nat) : Bool × List Int :=
  if conditions = 255 then (false, List.replicate count 77)
  else matchLoop code start conditions longest text (text.length+1) position
    (previousRune text position) [] false (List.replicate count (-1))

theorem runMatch_impossible (code : Array Inst) (start : Nat) (longest : Bool)
    (text : List Nat) (position count : Nat) :
    runMatch code start 255 longest text position count = (false, List.replicate count 77) := rfl

end GoLean.Regexp.MachineMatch
