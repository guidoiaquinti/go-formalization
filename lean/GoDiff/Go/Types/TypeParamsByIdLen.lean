import GoDiff.Math.Bits.Tuple
import GoLean.Go.Types.TypeParamsByIdLen

open GoLean.Go.Types.TypeParamsByIdLen

def main : IO Unit := runTuple fun row => do
  let capacity :: raw := row | throw (IO.userError "expected capacity and slot identities")
  let slots := raw.map fun code => if code < 0 then none else some code.toNat
  return toString (len ⟨slots, capacity.toNat⟩)
