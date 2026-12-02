import GoDiff.Math.Bits.Tuple
import GoLean.Crypto.Ecdh.X25519String

def main : IO Unit := runTuple fun row => do
  if row == [2] then
    let singleton := 0
    return if GoLean.Crypto.Ecdh.x25519 singleton == some singleton then "singleton" else "other"
  let present ← match row with
    | [0] => pure false
    | [1] => pure true
    | _ => throw (IO.userError "expected receiver presence")
  return GoLean.Crypto.Ecdh.x25519CurveString present
