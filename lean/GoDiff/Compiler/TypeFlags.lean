import GoLean.Compiler.TypeFlags
import GoDiff.Math.Bits.Tuple

open GoLean.Compiler.TypeFlags

private def wire (read : Bool) (updated : BitVec 8) : String :=
  s!"{if read then 1 else 0}:{updated.toNat}"

def main : IO Unit := runTuple fun row => do
  let [word, bit] := row | throw (IO.userError "expected a flag word and replacement bit")
  let flags ← wordInput 8 word
  let b := bit != 0
  return String.intercalate "," [
    wire (readNotInHeap flags) (writeNotInHeap flags b),
    wire (readNoalg flags) (writeNoalg flags b),
    wire (readDeferwidth flags) (writeDeferwidth flags b),
    wire (readRecur flags) (writeRecur flags b),
    wire (readIsShape flags) (writeIsShape flags b),
    wire (readHasShape flags) (writeHasShape flags b),
    wire (readIsFullyInstantiated flags) (writeIsFullyInstantiated flags b)]
