import GoDiff.Math.Bits.Tuple
import GoLean.Reflect.ValueOf

open GoLean.Reflect

def main : IO Unit := runTuple fun row => do
  let [shape, n] := row | throw (IO.userError "expected fixture shape and payload")
  let input : ValueOfInput ← match shape with
    | 0 => pure .nilInterface
    | 1 | 2 | 3 | 4 => pure (.scalar shape.toNat n)
    | 5 => pure (.reference 5 0 0)
    | 6 => pure (.reference 5 1 n)
    | 7 => pure (.reference 6 0 0)
    | 8 => pure (.reference 6 1 n)
    | 9 => pure (.reference 7 0 0)
    | 10 => pure (.reference 8 0 0)
    | 11 => pure (.reference 9 0 0)
    | _ => throw (IO.userError "unknown fixture shape")
  let result := valueOf input
  return s!"{result.valid} {result.descriptor} {result.payload} {result.nilReference} {result.canInterface} {result.canAddr} {result.canSet} {result.identity}"
