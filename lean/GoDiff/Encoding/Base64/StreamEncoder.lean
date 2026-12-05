import GoDiff.Math.Bits.Tuple
import GoLean.Encoding.Base64.StreamEncoder

open GoLean.Encoding.Base64

private def render (bytes : List (BitVec 8)) : String :=
  String.intercalate " " (toString bytes.length :: bytes.map (fun b => toString b.toNat))

private def step (state : EncoderState) (count : Nat) : String :=
  s!"{count} {state.failed} {render state.pending} {state.calls.length}"

def main : IO Unit := runTuple fun row => do
  let raw :: failAt :: split :: input := row
    | throw (IO.userError "expected padding flag, failure index, split and data")
  let alphabetBytes := "ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz0123456789+/".toList.toArray
  let alphabet : Alphabet := fun i => BitVec.ofNat 8 ((alphabetBytes[i]?.getD 'A').toNat)
  let pad := if raw == 0 then some 61 else none
  let input ← input.mapM (wordInput 8)
  let writer := fun i (_ : List (BitVec 8)) => (Int.ofNat i == failAt)
  let (first, n) := encoderWrite alphabet pad writer newEncoder (input.take split.toNat)
  let (second, m) := encoderWrite alphabet pad writer first (input.drop split.toNat)
  let closed := encoderClose alphabet pad writer second
  let again := encoderClose alphabet pad writer closed
  return String.intercalate " / "
    ([step first n, step second m, step closed 0, step again 0] ++ again.calls.map render)
