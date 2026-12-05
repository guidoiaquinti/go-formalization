import GoDiff.Math.Bits.Tuple
import GoLean.Internal.Trace.Traceviewer.MMUCache

open GoLean.Internal.Trace.Traceviewer

private def render (result : CacheResult) : String :=
  match result with
  | .empty => "-"
  | .success token => s!"s:{token}"
  | .error token => s!"e:{token}"

private def run (cache : MMUCache) : List Int → List String
  | flags :: mode :: token :: tail =>
    let initializer := if mode = 0 then CacheInit.result (.success token.toNat)
      else if mode = 1 then .result (.error token.toNat) else .panic
    let (updated, result, initialized, panicked) := mmuGet cache flags initializer
    s!"{initialized}:{panicked}:{render result}" :: run updated tail
  | _ => []

def main : IO Unit := runTuple fun row => do
  let _ :: requests := row | throw (IO.userError "expected request profile")
  return String.intercalate "|" (run [] requests)
