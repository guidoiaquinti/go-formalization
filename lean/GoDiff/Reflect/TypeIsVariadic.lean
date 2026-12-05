import GoDiff.Math.Bits.Tuple
import GoLean.Reflect.TypeIsVariadic

open GoLean.Reflect.TypeIsVariadic

def main : IO Unit := runTuple fun row => do
  let descriptor ← match row with
    | [1, flags] =>
      let count ← wordInput 16 flags
      pure (.func count.toNat)
    | 0 :: points =>
      pure (.nonFunc (String.ofList (points.map fun point => Char.ofNat point.toNat)))
    | _ => throw (IO.userError "expected function count flags or a non-function name")
  return match isVariadic descriptor with
    | .ok value => toString value
    | .error message => "!" ++ message
