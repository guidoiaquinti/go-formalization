import GoLean.Compiler.IRNameAuxFlags
import GoDiff.Math.Bits.Tuple

open GoLean.Compiler.IRNameAuxFlags

private def wire (read : Bool) (updated : BitVec 16) : String :=
  s!"{if read then 1 else 0}:{updated.toNat}"

def main : IO Unit := runTuple fun row => do
  let [word, bit] := row | throw (IO.userError "expected a name flag word and replacement bit")
  let flags ← wordInput 16 word
  let b := bit != 0
  return String.intercalate "," [
    wire (readReadonly flags) (writeReadonly flags b),
    wire (readNeedzero flags) (writeNeedzero flags b),
    wire (readIsOutputParamHeapAddr flags) (writeIsOutputParamHeapAddr flags b),
    wire (readIsOutputParamInRegisters flags) (writeIsOutputParamInRegisters flags b),
    wire (readOpenDeferSlot flags) (writeOpenDeferSlot flags b),
    wire (readLibfuzzer8BitCounter flags) (writeLibfuzzer8BitCounter flags b),
    wire (readAlias flags) (writeAlias flags b)]
