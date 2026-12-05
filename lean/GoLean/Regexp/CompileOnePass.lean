import GoLean.Regexp.OnePassInsts
import GoLean.Regexp.OnePassSupport

namespace GoLean.Regexp.OnePass

open Syntax.ProgramWalk (Inst)

structure BuildState where
  code : Array Instruction
  runes : Array (List Int)
  nullable : Array Bool
  scheduled : List Nat
  visited : List Nat

private def schedule (s : BuildState) (pc : Nat) : BuildState :=
  if s.scheduled.contains pc then s else {s with scheduled := s.scheduled ++ [pc]}

private def update (s : BuildState) (pc : Nat) (i : Instruction)
    (runes : List Int) (nullable : Bool) : BuildState :=
  {s with
    code := s.code.set! pc i
    runes := s.runes.set! pc runes
    nullable := s.nullable.set! pc nullable}

private def foldRunes (origin : Nat) : Nat → Nat → List Int
  | 0, _ => []
  | fuel + 1, r =>
    if r = origin then []
    else Int.ofNat r :: foldRunes origin fuel (Strings.equalFoldSuccessor r)

private def runeIntervals (i : Inst) : List Int :=
  if i.op = 9 then [0,0x10ffff]
  else if i.op = 10 then [0,9,11,0x10ffff]
  else if i.runes.size = 1 && i.arg.testBit 0 then
    let r := i.runes[0]!
    let orbit := r :: foldRunes r.toNat 4 (Strings.equalFoldSuccessor r.toNat)
    (orbit.mergeSort).flatMap (fun x => [x,x])
  else if i.op = 8 then [i.runes[0]!,i.runes[0]!]
  else i.runes.toList

private def checkState (fuel pc : Nat) (s : BuildState) : Option BuildState :=
  match fuel with
  | 0 => none
  | fuel + 1 => do
    if s.visited.contains pc then return s
    let i := s.code[pc]!
    let s := {s with visited := pc :: s.visited}
    match i.inst.op with
    | 0 | 1 =>
      let s ← checkState fuel i.inst.out s
      let s ← checkState fuel i.inst.arg s
      let outMatches := s.nullable[i.inst.out]!
      let argMatches := s.nullable[i.inst.arg]!
      if outMatches && argMatches then none else
        let inst := if argMatches then {i.inst with out := i.inst.arg, arg := i.inst.out} else i.inst
        let inst := if outMatches || argMatches then {inst with op := 1} else inst
        let (runes, targets) ←
          (GoLean.Regexp.OnePassSupport.mergeRuneSets s.runes[inst.out]! s.runes[inst.arg]!
            inst.out inst.arg).toOption
        if targets.head? = some 0xffffffff then none
        else some (update s pc ⟨inst, some targets⟩ runes (outMatches || argMatches))
    | 2 | 3 | 6 =>
      let s ← checkState fuel i.inst.out s
      let runes := s.runes[i.inst.out]!
      let targets := List.replicate (runes.length/2+1) i.inst.out
      return update s pc {i with targets := some targets} runes s.nullable[i.inst.out]!
    | 4 | 5 => return {s with nullable := s.nullable.set! pc (i.inst.op = 4)}
    | 7 | 8 | 9 | 10 =>
      let s := {s with nullable := s.nullable.set! pc false}
      if (i.targets.getD []).isEmpty then
        let s := schedule s i.inst.out
        let runes := runeIntervals i.inst
        let targets := List.replicate (if i.inst.op = 9 then 1 else runes.length/2+1) i.inst.out
        let inst := if i.inst.op = 8 then {i.inst with op := 7} else i.inst
        return update s pc ⟨inst, some targets⟩ runes false
      else return s
    | _ => return s

private def build (fuel index : Nat) (s : BuildState) : Option BuildState :=
  match fuel with
  | 0 => none
  | fuel + 1 => do
    let some pc := s.scheduled[index]? | return s
    let next ← checkState (s.code.size+1) pc {s with visited := []}
    build fuel (index+1) next

/-- Go 1.27.0 src/regexp/onepass.go:293–454. Check epsilon paths
from each queued instruction and build the rune dispatch arrays. -/
def makeOnePass (code : Array Instruction) (start : Nat) : Option (Array Instruction) :=
  if code.size ≥ 1000 then none
  else do
    let s ← build (code.size+1) 0
      ⟨code, Array.replicate code.size [], Array.replicate code.size false, [start], []⟩
    return (List.range code.size).toArray.map fun pc =>
      let i := s.code[pc]!
      {i with inst := {i.inst with runes := s.runes[pc]!.toArray}}

theorem makeOnePass_long (code : Array Instruction) (start : Nat) (long : 1000 ≤ code.size) :
    makeOnePass code start = none := by simp [makeOnePass, long]

private def admissible (code : Array Inst) (hasAlt : Bool) (i : Inst) : Bool :=
  let out := code[i.out]!.op
  if i.op = 0 || i.op = 1 then out ≠ 4 && code[i.arg]!.op ≠ 4
  else if i.op = 3 then out ≠ 4 || i.arg.testBit 3
  else out ≠ 4 || !hasAlt

/-- Go 1.27.0 src/regexp/onepass.go:459–504. Require a begin-text
anchor and admissible match edges before copying and compiling. -/
def compileOnePass (code : Array Inst) (start : Nat) : Option (Array Instruction) :=
  if start = 0 then none
  else
    let first := code[start]!
    if first.op ≠ 3 || !first.arg.testBit 2 then none
    else
      let hasAlt := code.any fun i => i.op = 0 || i.op = 1
      if !code.all (admissible code hasAlt) then none
      else (makeOnePass (onePassCopy code) start).map (fun c => cleanupOnePass c code)

theorem compileOnePass_noStart (code : Array Inst) : compileOnePass code 0 = none := rfl

end GoLean.Regexp.OnePass
