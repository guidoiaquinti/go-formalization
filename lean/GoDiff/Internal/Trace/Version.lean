import GoDiff.Math.Bits.Tuple
import GoLean.Internal.Trace.Version

open GoLean.Internal.Trace.Version

def main : IO Unit := runTuple fun row => do
  let [n, count, error] := row | throw (IO.userError "expected version, writer count, and error flag")
  let v ← wordInput 32 n
  let bytes := ("go 1." ++ toString v.toNat ++ " trace" ++ String.ofList [Char.ofNat 0, Char.ofNat 0, Char.ofNat 0]).toUTF8
  let writer := fun (value : String) =>
    if value.toUTF8 == bytes then (count.toNat, error != 0) else (0, false)
  let (written, failed) := writeHeader v writer
  return s!"{valid v} {written} {failed}"
