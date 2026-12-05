import GoDiff.Math.Bits.Tuple
import GoLean.Internal.Trace.Specs

open GoLean.Internal.Trace.Version

def main : IO Unit := runTuple fun row => do
  let [n] := row | throw (IO.userError "expected version")
  let version ← wordInput 32 n
  return match specs version (List.range 137) with
    | none => "nil"
    | some entries => String.intercalate "," (entries.map toString)
