import GoLean.Compiler.IRFuncFlagSetters
import GoDiff.Math.Bits.Tuple

open GoLean.Compiler.IRFuncFlagSetters

def main : IO Unit := runTuple fun row => do
  let [word, bit] := row | throw (IO.userError "expected a function flag word and replacement bit")
  let flags ← wordInput 16 word
  let b := bit != 0
  let values := [
    setDupok flags b,
    setWrapper flags b,
    setABIWrapper flags b,
    setNeedctxt flags b,
    setHasDefer flags b,
    setInlinabilityChecked flags b,
    setNeverReturns flags b,
    setOpenCodedDeferDisallowed flags b,
    setClosureResultsLost flags b,
    setIsPackageInit flags b]
  return String.intercalate "," (values.map (fun value => toString value.toNat))
