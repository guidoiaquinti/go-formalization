import GoDiff.Math.Bits.Tuple
import GoLean.Reflect.ToType

open GoLean.Reflect.ToType

def main : IO Unit := runTuple fun row => do
  let [identity] := row | throw (IO.userError "expected descriptor identity")
  return match toType (if identity == 0 then none else some identity.toNat) with
  | .nilInterface => "nil interface"
  | .rtype value => s!"rtype:{value}"
