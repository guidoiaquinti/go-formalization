import GoLean.Go.Types.AllBasic
import GoDiff.Math.Bits.Tuple

open GoLean.Go.Types.AllBasic

private def subject (mode : Nat) (left right : Flags) : Subject :=
  match mode with
  | 0 | 1 | 2 => .underlying (some left)
  | 3 | 10 => .underlying none
  | 4 | 5 => .parameter []
  | 6 => .parameter [some left]
  | 7 | 8 => .parameter [some left, some right]
  | 9 => .parameter [some left, none]
  | 11 | 12 => .underlyingPanics
  | _ => .parameter [some 2, some 32]

private def render : Option Bool → String
  | none => "panic"
  | some v => toString v

def main : IO Unit := runTuple fun row => do
  let [mode, a, b, m] := row | throw (IO.userError "invalid allBasic fixture")
  let s := subject mode.toNat (← wordInput 8 a) (← wordInput 8 b)
  let mask ← wordInput 8 m
  return String.intercalate "|" ([allBasic s mask, allBoolean s, allInteger s, allUnsigned s,
    allNumeric s, allString s, allOrdered s, allNumericOrString s].map render)
