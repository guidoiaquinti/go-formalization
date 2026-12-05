import GoDiff.Math.Bits.Tuple
import GoLean.Regexp.OnePassInsts

open GoLean.Regexp.OnePass
open GoLean.Regexp.Syntax.ProgramWalk (Inst)

private def fmtList {α : Type} [ToString α] (xs : List α) : String :=
  "[" ++ String.intercalate "," (xs.map toString) ++ "]"

private def fmtCode (xs : Array Instruction) : String :=
  String.intercalate ";" (xs.toList.map fun i =>
    s!"{i.inst.op}:{i.inst.out}:{i.inst.arg}:{fmtList i.inst.runes.toList}:{(i.targets.map fmtList).getD "nil"}")

private def decode : List Int → List Inst
  | op :: out :: arg :: rune :: rest =>
    ⟨op.toNat, out.toNat, arg.toNat, #[rune]⟩ :: decode rest
  | _ => []

def main : IO Unit := runTuple fun row => do
  let inspect :: flavor :: r :: extra :: query :: altOp :: pat :: fold :: rest := row
    | throw (IO.userError "expected one-pass fixture")
  let prefixCode : Array Inst := #[
    ⟨if flavor = 0 then 4 else if flavor = 1 then 7 else 3, 1, 4, #[r]⟩,
    ⟨if flavor = 6 then 4 else if flavor = 4 || flavor = 7 then 6 else 7, 2, 0,
      #[if flavor = 5 then 0xfffd else r]⟩,
    ⟨if flavor = 7 || flavor = 4 then 8 else 3, 3,
      if flavor = 4 then 1 else if flavor = 3 then 0 else 8, #[extra]⟩,
    ⟨if flavor = 7 then 7 else 4, 4, 0, #[r]⟩,
    ⟨3, 5, 8, #[]⟩, ⟨4, 0, 0, #[]⟩]
  let (bytes, complete, pc) := onePassPrefix prefixCode 0
  let runes : Array Int := if pat = 0 then #[] else if pat = 1 then #[r] else #[65,90,97,122]
  let target := onePassNext ⟨⟨altOp.toNat, 99, fold.toNat, runes⟩, some [3,5]⟩ query
  let original := (decode rest).toArray
  let modified : Array Instruction := original.map fun i => ⟨{i with op := 7, out := 19}, some [22]⟩
  return s!"{iop ⟨inspect.toNat, 0, 0, #[]⟩} | {(target.map toString).getD "panic"} | {fmtList bytes} {if complete then 1 else 0} {pc} | {fmtCode (onePassCopy original)} | {fmtCode (cleanupOnePass modified original)}"
