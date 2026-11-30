import GoLean.Compiler.TypeCompositeAccess
import GoDiff.Math.Bits.Tuple

open GoLean.Compiler.TypeCompositeAccess

def main : IO Unit := runTuple fun row => do
  let [tag, element, bound, direction] := row | throw (IO.userError "expected composite metadata")
  let n := element.toNat
  let t : CompositeType :=
    match tag.toNat with
    | 1 => .pointer n
    | 2 => .unsafePointer
    | 3 => .array n bound.toNat
    | 4 => .channel n direction.toNat
    | 5 => .interfaceType
    | 6 => .map ((n + 1) % 4) n
    | 7 => .slice n
    | 8 => .stringType
    | 9 => .structType
    | _ => .other
  let flags := [isPtr t,isUnsafePtr t,isArray t,isChan t,isInterface t,isMap t,isSlice t,isString t,isStruct t]
  let metadata := [elem t,numElem t,chanDir t].map fun value => (value.map toString).getD "-"
  return String.intercalate "|" (flags.map toString ++ metadata)
