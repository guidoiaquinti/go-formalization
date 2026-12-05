import GoDiff.Math.Bits.Tuple
import GoLean.IO.WriteString

def main : IO Unit := runTuple fun row => do
  let direct :: count :: failure :: bytes := row | throw (IO.userError "expected writer profile and bytes")
  let payload := bytes.map Int.toNat
  let callback (tag : String) (written : List Nat) :=
    if written == payload then s!"{tag} {count} {failure}" else "wrong payload"
  let fallback := callback "bytes"
  let stringWriter := if direct == 1 then some (callback "string") else none
  return GoLean.IO.writeString payload stringWriter fallback
