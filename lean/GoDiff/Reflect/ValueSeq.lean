import GoDiff.Math.Bits.Tuple
import GoLean.Reflect.ValueSeq

open GoLean.Reflect.ValueSeq

def main : IO Unit := runTuple fun row => do
  let budget :: shape :: data := row | throw (IO.userError "expected yield budget and fixture shape")
  let receiver : Receiver ←
    if shape == 20 then pure (.stringBytes (data.map Int.toNat))
    else if shape == 21 then pure (.unsupported "bool")
    else if shape == 22 then pure (.unsupported "*int")
    else if shape == 23 then pure (.unsupported "func() int")
    else do
      let [n] := data | throw (IO.userError "expected an integer bound or indexed length")
      pure (if shape < 15 then .integer (shape.toNat + 1) n else .indexed n.toNat)
  match valueSeq receiver budget.toNat with
  | .error msg => return "!" ++ msg
  | .ok yields => return "|" ++ String.intercalate "," (yields.map fun (descriptor, index) => s!"{descriptor}:{index}")
