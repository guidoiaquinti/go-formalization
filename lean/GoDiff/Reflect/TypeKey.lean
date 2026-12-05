import GoDiff.Math.Bits.Tuple
import GoLean.Reflect.TypeKey

open GoLean.Reflect.TypeKey

def main : IO Unit := runTuple fun row => do
  let kind :: element :: key :: points := row |
    throw (IO.userError "expected kind, element descriptor, map key and type name")
  let name := String.ofList (points.map fun point => Char.ofNat point.toNat)
  return match typeKey ⟨kind.toNat, element.toNat, key.toNat, name⟩ with
    | .error msg => "!" ++ msg
    | .ok descriptor => toString descriptor
