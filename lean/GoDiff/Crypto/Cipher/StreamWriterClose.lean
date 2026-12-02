import GoDiff.Math.Bits.Tuple
import GoLean.Crypto.Cipher.StreamWriterClose

open GoLean.Crypto.Cipher

def main : IO Unit := runTuple fun row => do
  let [kind] := row | throw (IO.userError "expected closer profile")
  let closer ← match kind with
    | 0 => pure none
    | 1 => pure (some .success)
    | 2 => pure (some (.error 1))
    | 3 => pure (some (.error 2))
    | 4 => pure (some (.panicked 1))
    | _ => throw (IO.userError "unknown closer profile")
  let (result, calls) := streamWriterClose closer
  let value := match result with
    | .success => "nil"
    | .error id => s!"error {id}"
    | .panicked id => s!"panic {id}"
  return s!"{value}|{calls}"
