import GoLean.Regexp.Syntax.ProgramText
import GoDiff.Math.Bits.Tuple

open GoLean.Regexp.Syntax.ProgramWalk (Inst)
open GoLean.Regexp.Syntax.ProgramText

private def words : Nat → List Int → List (List Nat) → Option (List (List Nat) × List Int)
  | 0, input, result => some (result.reverse, input)
  | fuel + 1, size :: input, result =>
    if size < 0 || input.length < size.toNat then none
    else words fuel (input.drop size.toNat) ((input.take size.toNat).map Int.toNat :: result)
  | _ + 1, [], _ => none

private def instructions : Nat → List Int → List (Inst × Bool) → Option (List (Inst × Bool))
  | 0, [], result => some result.reverse
  | fuel + 1, op :: out :: arg :: nilRunes :: size :: input, result =>
    if size < 0 || input.length < size.toNat then none
    else
      let inst : Inst := ⟨op.toNat, out.toNat, arg.toNat, (input.take size.toNat).toArray⟩
      instructions fuel (input.drop size.toNat) ((inst, nilRunes != 0) :: result)
  | _, _, _ => none

private def bytes (s : String) : List Nat := s.toUTF8.data.toList.map UInt8.toNat

private def wire (fields : List (List Nat)) : String :=
  String.intercalate "|" (fields.map fun field => String.intercalate "," (field.map toString))

def main : IO Unit := runTuple fun row => do
  let start :: value :: argCount :: instCount :: input := row
    | throw (IO.userError "expected start, integer, argument count and instructions")
  let some (initial :: code :: expression :: args, fields) := words (argCount.toNat + 3) input []
    | throw (IO.userError "invalid byte strings")
  let some program := instructions instCount.toNat fields []
    | throw (IO.userError "invalid instruction vector")
  let (inst, nilRunes) := program.head?.getD (default, true)
  return wire [errorCodeString code, errorString code expression, bw initial args,
    bytes (u32 (BitVec.ofNat 32 value.toNat)), bytes (instString inst nilRunes),
    dumpInst initial inst nilRunes, bytes (progString start program), dumpProg initial start program]
