import GoDiff.Math.Bits.Tuple
import GoLean.Reflect.TypeChanDir

open GoLean.Reflect.TypeChanDir

def main : IO Unit := runTuple fun row => do
  let descriptor ← match row with
    | [1] => pure (.channel .receive)
    | [2] => pure (.channel .send)
    | [3] => pure (.channel .both)
    | 0 :: points =>
      pure (.other (String.ofList (points.map fun point => Char.ofNat point.toNat)))
    | _ => throw (IO.userError "expected channel direction or rejected type name")
  return match typeChanDir descriptor with
    | .error msg => "!" ++ msg
    | .ok direction => toString direction
