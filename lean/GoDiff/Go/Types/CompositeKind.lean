import GoDiff.Math.Bits.Tuple
import GoLean.Go.Types.CompositeKind

open GoLean.Go.Types.CompositeKind

private def decode : Int → Option UnderlyingKind
  | 0 => some .basic
  | 1 => some .array
  | 2 => some .slice
  | 3 => some .struct
  | 4 => some .pointer
  | 5 => some .signature
  | 6 => some .interface
  | 7 => some .map
  | 8 => some .channel
  | 9 => some .tuple
  | 10 => some .union
  | _ => none

def main : IO Unit := runTuple fun row => do
  let [code] := row | throw (IO.userError "incomplete underlying kind")
  let some kind := decode code | throw (IO.userError "invalid underlying kind")
  return "kind:" ++ compositeKind kind
