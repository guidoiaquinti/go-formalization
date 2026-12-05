import GoDiff.Math.Bits.Tuple
import GoLean.Reflect.LenNonSlice

open GoLean.Reflect.LenNonSlice

def main : IO Unit := runTuple fun row => do
  let input : Input ← match row with
    | [17, n] => pure (.array n.toNat)
    | [18, queued, capacity] => pure (.channel queued.toNat capacity.toNat)
    | [21, entries] => pure (.map entries.toNat)
    | [22, n] => pure (.pointer (some n.toNat))
    | [22] => pure (.pointer none)
    | 24 :: bytes => pure (.text (bytes.map Int.toNat))
    | [kind] => pure (.unsupported kind.toNat)
    | _ => throw (IO.userError "invalid length fixture")
  return match lenNonSlice input with
    | .ok length => toString length
    | .error .pointerToNonArray => "!reflect: call of reflect.Value.Len on ptr to non-array Value"
    | .error (.valueError method kind) => s!"!{method}:{kind}"
