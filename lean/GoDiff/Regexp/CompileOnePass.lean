import GoDiff.Math.Bits.Tuple
import GoLean.Regexp.CompileOnePass

open GoLean.Regexp.OnePass
open GoLean.Regexp.Syntax.ProgramWalk (Inst)

private def words {α : Type} [ToString α] (xs : List α) : String :=
  "[" ++ String.intercalate "," (xs.map toString) ++ "]"

private def describe (code : Option (Array Instruction)) : String :=
  match code with
  | none => "nil"
  | some xs => String.intercalate ";" (xs.toList.map fun i =>
    s!"{i.inst.op}:{i.inst.out}:{i.inst.arg}:{words i.inst.runes.toList}:{(i.targets.map words).getD "nil"}")

private def decode : Nat → List Int → List Inst
  | fuel+1, op :: out :: arg :: count :: rest =>
    ⟨op.toNat, out.toNat, arg.toNat, (rest.take count.toNat).toArray⟩ :: decode fuel (rest.drop count.toNat)
  | _, _ => []

def main : IO Unit := runTuple fun row => do
  let start :: data := row
    | throw (IO.userError "expected one-pass program")
  let code := (decode data.length data).toArray
  return s!"{describe (compileOnePass code start.toNat)} | {describe (makeOnePass (onePassCopy code) start.toNat)}"
