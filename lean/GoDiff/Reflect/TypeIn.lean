import GoDiff.Math.Bits.Tuple
import GoLean.Reflect.TypeIn

open GoLean.Reflect.TypeIn

def main : IO Unit := runTuple fun row => do
  let kind :: index :: data := row | throw (IO.userError "expected descriptor kind and index")
  let descriptor := if kind == 1 then Descriptor.function (data.map Int.toNat)
    else Descriptor.other (String.ofList (data.map fun point => Char.ofNat point.toNat))
  return match typeIn descriptor index with
    | .ok identity => toString identity
    | .error message => "!" ++ message
