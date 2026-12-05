import GoDiff.Math.Bits.Tuple
import GoLean.Reflect.TypeNumOut

open GoLean.Reflect.TypeNumOut

def main : IO Unit := runTuple fun row => do
  let descriptor ← match row with
    | [1, packed] => do
      let raw ← wordInput 16 packed
      pure (.func raw.toNat)
    | 0 :: points =>
      pure (.nonFunc (String.ofList (points.map fun point => Char.ofNat point.toNat)))
    | _ => throw (IO.userError "expected packed result count or rejected type name")
  return match typeNumOut descriptor with
    | .error msg => "!" ++ msg
    | .ok count => toString count
