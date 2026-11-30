import GoLean.Compiler.SyntaxExprFlags
import GoDiff.Math.Bits.Tuple

open GoLean.Compiler.SyntaxExprFlags

private def wire (flag : Bool) (updated : BitVec 16) : String :=
  s!"{if flag then 1 else 0}:{updated.toNat}"

def main : IO Unit := runTuple fun row => do
  let [value] := row | throw (IO.userError "expected one syntax flag word")
  let word ← wordInput 16 value
  return String.intercalate "," [
    wire (readIsVoid word) (setIsVoid word),
    wire (readIsType word) (setIsType word),
    wire (readIsBuiltin word) (setIsBuiltin word),
    wire (readIsValue word) (setIsValue word),
    wire (readIsNil word) (setIsNil word),
    wire (readAddressable word) (setAddressable word),
    wire (readAssignable word) (setAssignable word),
    wire (readHasOk word) (setHasOk word),
    wire (readIsRuntimeHelper word) (setIsRuntimeHelper word)]
