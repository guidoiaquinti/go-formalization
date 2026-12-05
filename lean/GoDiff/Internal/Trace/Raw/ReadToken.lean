import GoDiff.Math.Bits.Tuple
import GoLean.Internal.Trace.Raw.ReadToken

open GoLean.Internal.Trace.Raw

def main : IO Unit := runTuple fun row => do
  let _ :: bytes := row | throw (IO.userError "expected input row")
  let (token, rest) := readToken (bytes.map Int.toNat)
  let render := fun (part : List Nat) => String.intercalate "," (part.map toString)
  return s!"{render token}|{render rest}"
