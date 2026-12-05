import GoDiff.Math.Bits.Tuple
import GoLean.Encoding.Ascii85.StreamEncoder

open GoLean.Encoding.Ascii85

private def render (bytes : List Nat) : String :=
  String.intercalate " " (toString bytes.length :: bytes.map toString)

private def step (state : EncoderState) (count : Nat) : String :=
  s!"{count} {state.failed} {render state.pending} {state.calls.length}"

def main : IO Unit := runTuple fun row => do
  let failAt :: split :: input := row
    | throw (IO.userError "expected failure index, split and data")
  let input := input.map Int.toNat
  let writer := fun i (_ : List Nat) => (Int.ofNat i == failAt)
  let (first, n) := encoderWrite writer newEncoder (input.take split.toNat)
  let (second, m) := encoderWrite writer first (input.drop split.toNat)
  let closed := encoderClose writer second
  let again := encoderClose writer closed
  return String.intercalate " / "
    ([step first n, step second m, step closed 0, step again 0] ++ again.calls.map render)
