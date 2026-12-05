import GoDiff.Math.Bits.Tuple
import GoLean.Encoding.Base32.NewEncoding

open GoLean.Encoding.Base32

def main : IO Unit := runTuple fun row => do
  let _ :: input := row | throw (IO.userError "expected alphabet row")
  let alphabet ← input.mapM (wordInput 8)
  match newEncoding alphabet with
  | .error code => return toString code
  | .ok state =>
    let entries := state.decodeEntries.map fun (byte, index) => s!"{byte.toNat}:{index}"
    return String.intercalate " " (s!"0 {state.pad}" :: entries)
