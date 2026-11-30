import GoLean.Compiler.IRNameFlags
import GoDiff.Math.Bits.Tuple

open GoLean.Compiler.IRNameFlags

private def wire (read : Bool) (updated : BitVec 16) : String :=
  s!"{if read then 1 else 0}:{updated.toNat}"

def main : IO Unit := runTuple fun row => do
  let [word, bit] := row | throw (IO.userError "expected a name flag word and replacement bit")
  let flags ← wordInput 16 word
  let b := bit != 0
  return String.intercalate "," [
    wire (readAutoTemp flags) (writeAutoTemp flags b),
    wire (readUsed flags) (writeUsed flags b),
    wire (readIsClosureVar flags) (writeIsClosureVar flags b),
    wire (readAddrtaken flags) (writeAddrtaken flags b),
    wire (readInlFormal flags) (writeInlFormal flags b),
    wire (readInlLocal flags) (writeInlLocal flags b),
    wire (readCoverageAuxVar flags) (writeCoverageAuxVar flags b),
    wire (readNonMergeable flags) (writeNonMergeable flags b)]
