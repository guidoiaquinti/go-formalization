import GoDiff.Math.Bits.Tuple
import GoLean.Regexp.Execute

open GoLean.Regexp.Execution
open GoLean.Regexp.Syntax.ProgramWalk (Inst)
open GoLean.Regexp.OnePass (Instruction)

private def render (xs : Option (List Int)) : String :=
  (xs.map (fun xs => "[" ++ String.intercalate "," (xs.map toString) ++ "]")).getD "nil"

private def decode : Nat → List Int → List Instruction
  | fuel+1, op :: out :: arg :: runeCount :: nextCount :: rest =>
    let runes := (rest.take runeCount.toNat).toArray
    let rest := rest.drop runeCount.toNat
    let targets := if nextCount < 0 then none else some ((rest.take nextCount.toNat).map Int.toNat)
    ⟨⟨op.toNat, out.toNat, arg.toNat, runes⟩, targets⟩ :: decode fuel (rest.drop nextCount.toNat)
  | _, _ => []

def main : IO Unit := runTuple fun row => do
  let longest :: start :: cond :: minimum :: textLen :: oneStart :: oneCond :: oneEnd ::
      prefixLen :: pos :: count :: dstMode :: byteLen :: primaryLen :: rest := row
    | throw (IO.userError "expected regexp execution fixture")
  let text := (rest.take textLen.toNat).map Int.toNat
  let rest := rest.drop textLen.toNat
  let literal := (rest.take prefixLen.toNat).map Int.toNat
  let rest := rest.drop prefixLen.toNat
  let oneText := (rest.take byteLen.toNat).map Int.toNat
  let rest := rest.drop byteLen.toNat
  let primary := (decode primaryLen.toNat rest).toArray
  let rawCount := primary.toList.foldl (fun n i =>
    n + 5 + i.inst.runes.size + (i.targets.getD []).length) 0
  let rest := rest.drop rawCount
  let oneCode := (decode rest.length rest).toArray
  let code := primary.map Instruction.inst
  let p : OnePassProgram := ⟨oneCode, oneStart.toNat, oneCond.toNat, literal, oneEnd.toNat⟩
  let m := doMatch code start.toNat cond.toNat minimum.toNat (longest = 1) none text
  let mOne := doMatch #[] 0 0 0 false (some p) oneText
  let dst := if dstMode = 0 then none else if dstMode = 1 then some [] else some [99]
  return s!"{if m then 1 else 0} | {if mOne then 1 else 0} | {render (doOnePass p oneText pos.toNat count.toNat dst)}"
