import GoDiff.Math.Bits.Tuple
import GoLean.Text.Template.Parse.SimplifyComplex

open GoLean.Text.Template.Parse

def main : IO Unit := runTuple fun row => do
  let [present, flags, oldSigned, oldUnsigned, oldFloat, real, imaginary, signed, unsigned] := row |
    throw (IO.userError "expected number node fields and host cast results")
  let oldUnsigned ← wordInput 64 oldUnsigned
  let oldFloat ← wordInput 64 oldFloat
  let real ← wordInput 64 real
  let imaginary ← wordInput 64 imaginary
  let node : NumberNodeFields :=
    ⟨0, 0, 0, flags % 2 == 1, flags / 2 % 2 == 1, flags / 4 % 2 == 1, true,
      oldSigned, oldUnsigned, oldFloat, real, imaginary, [], 0⟩
  let result := numberNodeSimplifyComplex (if present == 0 then none else some node)
    ⟨Int64.ofInt signed, UInt64.ofNat unsigned.toNat⟩
  match result with
  | none => return "panic"
  | some node =>
    return s!"{node.isInt},{node.isUint},{node.isFloat},{node.int64},{node.uint64.toNat},{node.floatBits.toNat}"
