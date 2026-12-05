import GoDiff.Math.Bits.Tuple
import GoLean.Reflect.TypeNumIn

open GoLean.Reflect.TypeNumIn

def main : IO Unit := runTuple fun row => do
  let descriptor ← match row with
    | [1, inputs, outputs, variadic] => do
      let i ← wordInput 16 inputs
      let o ← wordInput 16 outputs
      pure (.function i o (variadic == 1))
    | 0 :: points =>
      pure (.other (String.ofList (points.map fun point => Char.ofNat point.toNat)))
    | _ => throw (IO.userError "expected function counts or rejected type name")
  return match typeNumIn descriptor with
    | .error msg => "!" ++ msg
    | .ok count => toString count
