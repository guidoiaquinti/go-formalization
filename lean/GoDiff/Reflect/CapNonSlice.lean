import GoDiff.Math.Bits.Tuple
import GoLean.Reflect.CapNonSlice

open GoLean.Reflect.CapNonSlice

def main : IO Unit := runTuple fun row => do
  let [kind, length, capacity, pointer] := row |
    throw (IO.userError "expected kind, length, capacity and array pointer flag")
  return match capNonSlice ⟨kind.toNat, length.toNat, capacity.toNat, pointer == 1⟩ with
    | .ok n => toString n
    | .error .pointerToNonArray => "!reflect: call of reflect.Value.Cap on ptr to non-array Value"
    | .error (.valueError method kind) => s!"!{method}:{kind}"
