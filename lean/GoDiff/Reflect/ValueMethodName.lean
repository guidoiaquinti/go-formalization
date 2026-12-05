import GoDiff.Math.Bits.Tuple
import GoLean.Reflect.ValueMethodName

open GoLean.Reflect.ValueMethodName

private def decode : List Int → List Char → List String
  | [], current => [String.ofList current.reverse]
  | point :: rest, current =>
    if point < 0 then String.ofList current.reverse :: decode rest []
    else decode rest (Char.ofNat point.toNat :: current)

def main : IO Unit := runTuple fun row => pure (valueMethodName (decode row []))
