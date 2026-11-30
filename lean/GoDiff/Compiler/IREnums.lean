import GoLean.Compiler.IREnums
import GoDiff.Math.Bits.Tuple

open GoLean.Compiler.IREnums

private def showBytes (s : String) : String :=
  String.intercalate "," (s.toUTF8.data.toList.map (toString ∘ UInt8.toNat))

def main : IO Unit := runTuple fun row => do
  let [op, kind, verb, plus] := row | throw (IO.userError "expected op, class, verb and plus flag")
  let op := op.toNat
  let slice := (opIsSlice3 op).map toString |>.getD "-"
  return s!"{opString op}:{opGoString op}:{showBytes (opFormat op (Char.ofNat verb.toNat) (plus != 0))}:{opIsCmp op}:{slice}:{classString kind.toNat}"
