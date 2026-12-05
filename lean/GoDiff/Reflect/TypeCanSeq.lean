import GoDiff.Math.Bits.Tuple
import GoLean.Reflect.TypeCanSeq

open GoLean.Reflect.TypeCanSeq
open GoLean.Reflect.CanRangeFunc (Callback Signature)

def main : IO Unit := runTuple fun row => do
  let [kind, arrayElement, sendOnly, nIn, nOut, variadic, callbackKind,
      callbackIn, callbackOut, callbackVariadic, plainBool] := row |
    throw (IO.userError "expected type capability projection")
  let callback : Option Callback := if callbackKind == 1 then
    some ⟨callbackIn.toNat, callbackOut.toNat, callbackVariadic == 1, plainBool == 1⟩
    else none
  let signature : Option Signature := if kind == 19 then
    some ⟨nIn.toNat, nOut.toNat, variadic == 1, callback⟩ else none
  return toString (typeCanSeq ⟨kind.toNat, arrayElement == 1, sendOnly == 1, signature⟩)
