import GoDiff.Math.Bits.Tuple
import GoLean.Encoding.Json.SemanticError

open GoLean.Encoding.Json

def main : IO Unit := runTuple fun row => do
  let [modal, kind, size, typeCode, pointerCode, offset, causeCode] := row
    | throw (IO.userError "expected seven SemanticError fields")
  return semanticErrorText (if modal == 0 then "cannot" else "unable to")
    (Char.ofNat kind.toNat) (String.ofList (List.replicate size.toNat '7'))
    (if typeCode == 0 then none else some "int")
    (if pointerCode == 0 then none else some "\"/a~1b\"")
    offset (if causeCode == 0 then none else some "detail")
