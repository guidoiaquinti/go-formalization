import GoLean.Compiler.IRFuncFlags
import GoDiff.Math.Bits.Tuple

open GoLean.Compiler.IRFuncFlags

def main : IO Unit := runTuple fun row => do
  let [word] := row | throw (IO.userError "expected a flag word")
  let flags ← wordInput 16 word
  let values := [
    readDupok flags,
    readWrapper flags,
    readABIWrapper flags,
    readNeedctxt flags,
    readHasDefer flags,
    readInlinabilityChecked flags,
    readNeverReturns flags,
    readOpenCodedDeferDisallowed flags,
    readClosureResultsLost flags,
    readIsPackageInit flags]
  return String.intercalate "" (values.map fun bit => if bit then "1" else "0")
