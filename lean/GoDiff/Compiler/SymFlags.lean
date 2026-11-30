import GoLean.Compiler.SymFlags
import GoDiff.Math.Bits.Tuple

open GoLean.Compiler.SymFlags

private def wire (read : Bool) (updated : BitVec 8) : String :=
  s!"{if read then 1 else 0}:{updated.toNat}"

def main : IO Unit := runTuple fun row => do
  let [word, bit] := row | throw (IO.userError "expected a flag word and replacement bit")
  let flags ← wordInput 8 word
  let b := bit != 0
  return String.intercalate "," [
    wire (readOnExportList flags) (writeOnExportList flags b),
    wire (readUniq flags) (writeUniq flags b),
    wire (readSiggen flags) (writeSiggen flags b),
    wire (readAsm flags) (writeAsm flags b),
    wire (readFunc flags) (writeFunc flags b)]
