import GoDiff.Math.Bits.Tuple
import GoLean.Reflect.TypeBits

open GoLean.Reflect.TypeBits

def main : IO Unit := runTuple fun row => do
  let descriptor ← match row with
    | [0] => pure none
    | 1 :: kind :: size :: points =>
      pure (some ⟨kind.toNat, size.toNat, String.ofList (points.map fun point => Char.ofNat point.toNat)⟩)
    | _ => throw (IO.userError "expected nil or kind, size and type name")
  return match typeBits descriptor with
    | .ok value => toString value
    | .error message => "!" ++ message
