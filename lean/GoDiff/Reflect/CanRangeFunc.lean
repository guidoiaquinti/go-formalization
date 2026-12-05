import GoDiff.Math.Bits.Tuple
import GoLean.Reflect.CanRangeFunc

open GoLean.Reflect.CanRangeFunc

def main : IO Unit := runTuple fun row => do
  let [arity, funcKind, nIn, nOut, variadic, callbackKind, callbackIn,
      callbackOut, callbackVariadic, plainBool] := row |
    throw (IO.userError "expected signature projection")
  let callback := if callbackKind == 1 then
    some ⟨callbackIn.toNat, callbackOut.toNat, callbackVariadic == 1, plainBool == 1⟩
    else none
  let signature := if funcKind == 1 then
    some ⟨nIn.toNat, nOut.toNat, variadic == 1, callback⟩ else none
  return toString (canRangeFunc signature arity.toNat)
