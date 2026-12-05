import GoLean.Regexp.MachineMatch
import GoLean.Regexp.OnePassInsts

namespace GoLean.Regexp.Execution

open Syntax.ProgramWalk (Inst matchRune)

structure OnePassProgram where
  code : Array OnePass.Instruction
  start : Nat
  conditions : Nat
  literalPrefix : List Nat
  prefixEnd : Nat

private def appendCaptures (dst : Option (List Int)) (caps : List Int) : Option (List Int) :=
  if caps.isEmpty then dst else some (dst.getD [] ++ caps)

private def execute (p : OnePassProgram) (text : List Nat)
    (dst : Option (List Int)) : Nat → Nat → Nat → List Int → Option (List Int)
  | 0, _, _, _ => none
  | fuel+1, pc, position, captures =>
    let i := p.code[pc]!
    let (rune, width) := MachineMatch.readRune text position
    let previous := MachineMatch.previousRune text position
    match i.inst.op with
    | 0 | 1 =>
      (OnePass.onePassNext i rune).bind fun target => execute p text dst fuel target position captures
    | 2 => execute p text dst fuel i.inst.out position (captures.set i.inst.arg position)
    | 3 =>
      if lazyFlagMatch previous rune (BitVec.ofNat 8 i.inst.arg) then
        execute p text dst fuel i.inst.out position captures else none
    | 4 => appendCaptures dst ((captures.set 0 0).set 1 position)
    | 6 => execute p text dst fuel i.inst.out position captures
    | 7 | 8 | 9 | 10 =>
      let accepted := if i.inst.op = 7 then matchRune i.inst rune
        else if i.inst.op = 8 then i.inst.runes[0]! == rune
        else i.inst.op = 9 || rune != 10
      if accepted && width > 0 then execute p text dst fuel i.inst.out (position+width) captures
      else none
    | _ => none

/-- Go 1.27.0 src/regexp/exec.go:397–510, on a bounded in-memory
input and compiled one-pass program. Track capture updates and prefix acceleration. -/
def doOnePass (p : OnePassProgram) (text : List Nat) (position count : Nat)
    (dst : Option (List Int)) : Option (List Int) :=
  if p.conditions = 255 then none
  else
    let (rune, _) := MachineMatch.readRune text position
    let prefixReady := position = 0 && !p.literalPrefix.isEmpty &&
      lazyFlagMatch (-1) rune (BitVec.ofNat 8 p.code[p.start]!.inst.arg)
    let fuel := (text.length+1)*(p.code.size+1)
    let captures := List.replicate count (-1)
    if prefixReady then
      if text.take p.literalPrefix.length = p.literalPrefix then
        execute p text dst fuel p.prefixEnd p.literalPrefix.length captures
      else none
    else execute p text dst fuel p.start position captures

theorem doOnePass_impossible (p : OnePassProgram) (text : List Nat) (position count : Nat)
    (dst : Option (List Int)) (impossible : p.conditions = 255) :
    doOnePass p text position count dst = none := by simp [doOnePass, impossible]

/-- Go 1.27.0 src/regexp/exec.go:513–515 and the in-memory find path.
Use the no-capture result, with a nonnil destination on successful empty matches.
The ordinary NFA gives the Boolean search result for the non-one-pass case. -/
def doMatch (code : Array Inst) (start conditions minimum : Nat) (longest : Bool)
    (onepass : Option OnePassProgram) (text : List Nat) : Bool :=
  if text.length < minimum then false
  else
    match onepass with
    | some p => (doOnePass p text 0 0 (some [])).isSome
    | none => (MachineMatch.runMatch code start conditions longest text 0 0).1

theorem doMatch_short (code : Array Inst) (start conditions minimum : Nat) (longest : Bool)
    (onepass : Option OnePassProgram) (text : List Nat) (short : text.length < minimum) :
    doMatch code start conditions minimum longest onepass text = false := by simp [doMatch, short]

end GoLean.Regexp.Execution
