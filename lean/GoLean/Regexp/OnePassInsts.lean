import GoLean.Regexp.Syntax.ProgramWalk
import GoLean.Regexp.Syntax.EmptyWidth
import GoLean.Unicode.Utf8.AppendRune

namespace GoLean.Regexp.OnePass

open Syntax.ProgramWalk (Inst matchRunePos)

structure Instruction where
  inst : Inst
  targets : Option (List Nat)
  deriving Inhabited

/-- Go 1.27.0 src/regexp/onepass.go:86–94. Collapse specialized rune opcodes. -/
def iop (i : Inst) : Nat :=
  ((Syntax.instOp (some (BitVec.ofNat 8 i.op))).getD 0).toNat

theorem iop_rune1 (i : Inst) (op : i.op = 8) : iop i = 7 := by
  simp [iop, Syntax.instOp, op]

/-- Go 1.27.0 src/regexp/onepass.go:75–84. A matching rune selects
its parallel target. Only AltMatch has a nonmatching Out fallback. -/
def onePassNext (i : Instruction) (r : Int) : Option Nat :=
  let index := matchRunePos i.inst r
  if index ≥ 0 then (i.targets.getD [])[index.toNat]?
  else some (if i.inst.op = 1 then i.inst.out else 0)

theorem onePassNext_fallback (i : Instruction) (r : Int)
    (miss : matchRunePos i.inst r < 0) (altMatch : i.inst.op = 1) :
    onePassNext i r = some i.inst.out := by
  simp [onePassNext, Int.not_le.mpr miss, altMatch]

private def skipLeadingNops (code : Array Inst) : Nat → Nat → Nat
  | 0, pc => pc
  | fuel+1, pc =>
    if code[pc]!.op = 6 then skipLeadingNops code fuel code[pc]!.out else pc

private def collectPrefix (code : Array Inst) : Nat → Nat → List Nat → List Nat × Nat
  | 0, pc, bytes => (bytes, pc)
  | fuel+1, pc, bytes =>
    let i := code[pc]!
    if iop i = 7 && i.runes.size = 1 && i.arg % 2 = 0 && i.runes[0]! != 0xfffd then
      collectPrefix code fuel i.out (GoLean.Unicode.Utf8.appendRune bytes i.runes[0]!)
    else (bytes, pc)

/-- Go 1.27.0 src/regexp/onepass.go:41–71. Skip the mandatory begin
assertion and initial nops, then gather exact non-folded runes. -/
def onePassPrefix (code : Array Inst) (start : Nat) : List Nat × Bool × Nat :=
  let first := code[start]!
  if first.op ≠ 3 || !(first.arg.testBit 2) then ([], first.op = 4, start)
  else
    let pc := skipLeadingNops code code.size first.out
    let i := code[pc]!
    if iop i ≠ 7 || i.runes.size ≠ 1 then ([], i.op = 4, start)
    else
      let (bytes, stop) := collectPrefix code code.size pc []
      let last := code[stop]!
      (bytes, last.op = 3 && last.arg.testBit 3 && code[last.out]!.op = 4, stop)

theorem onePassPrefix_withoutBegin (code : Array Inst) (start : Nat) (notBegin : code[start]!.op ≠ 3) :
    onePassPrefix code start = ([], decide (code[start]!.op = 4), start) := by
  simp [onePassPrefix, notBegin]

private def isAlt (op : Nat) : Bool := op = 0 || op = 1

private def getEdge (code : Array Inst) (pc : Nat) (arg : Bool) : Nat :=
  if arg then code[pc]!.arg else code[pc]!.out

private def setEdge (code : Array Inst) (pc : Nat) (arg : Bool) (target : Nat) : Array Inst :=
  let i := code[pc]!
  code.set! pc (if arg then {i with arg := target} else {i with out := target})

private def rewriteAlt (code : Array Inst) (pc : Nat) : Array Inst :=
  let i := code[pc]!
  if !isAlt i.op then code
  else
    let useArg := isAlt code[i.arg]!.op
    let target := getEdge code pc useArg
    let other := getEdge code pc (!useArg)
    let targetInst := code[target]!
    if !isAlt targetInst.op || isAlt code[other]!.op then code
    else
      let backArg := targetInst.out ≠ pc && targetInst.arg = pc
      let code := if targetInst.out = pc || targetInst.arg = pc then
        setEdge code target backArg other else code
      if getEdge code pc (!useArg) = getEdge code target backArg then
        setEdge code pc useArg (getEdge code target (!backArg))
      else code

/-- Go 1.27.0 src/regexp/onepass.go:222–278. Copy instructions then
rewrite eligible empty alternative transitions in instruction order. -/
def onePassCopy (code : Array Inst) : Array Instruction :=
  let rewritten := (List.range code.size).foldl rewriteAlt code
  rewritten.map (fun i => ⟨i, none⟩)

theorem onePassCopy_empty : onePassCopy #[] = #[] := by simp [onePassCopy]

/-- Go 1.27.0 src/regexp/onepass.go:208–219. Clear unnecessary targets
and restore specialized rune instructions from the original code. -/
def cleanupOnePass (code : Array Instruction) (original : Array Inst) : Array Instruction :=
  (List.range original.size).foldl (fun saved index =>
    let old := original[index]!
    if old.op = 8 || old.op = 9 || old.op = 10 then saved.set! index ⟨old, none⟩
    else if old.op = 2 || old.op = 3 || old.op = 4 || old.op = 5 || old.op = 6 then
      saved.set! index {saved[index]! with targets := none}
    else saved) code

theorem cleanupOnePass_empty (code : Array Instruction) : cleanupOnePass code #[] = code := rfl

end GoLean.Regexp.OnePass
