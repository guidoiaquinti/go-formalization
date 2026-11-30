import GoDiff.Math.Bits.Tuple
import GoLean.Math.RandV2.ChaChaFraming

open GoLean.Math.RandV2

private def describe : GoLean.Bytes.Slice → String
  | none => "nil"
  | some (bytes, cap) => s!"{cap}:" ++ String.intercalate "," (bytes.map (toString ∘ BitVec.toNat))

def main : IO Unit := runTuple fun row => do
  let present :: cap :: size :: values := row |
    throw (IO.userError "expected presence, capacity, visible length and bytes")
  let bytes := values.map (BitVec.ofInt 8)
  let input := if present = 0 then none else some (bytes.take size.toNat, cap.toNat)
  let (rest, found) := cutPrefix input (bytes.drop size.toNat)
  let frame := match readUint8LengthPrefixed input with
    | .error _ => "panic"
    | .ok none => "false:nil:nil"
    | .ok (some (buf, rest)) => s!"true/{describe buf}/{describe rest}"
  return s!"{found}/{describe rest}|{frame}"
