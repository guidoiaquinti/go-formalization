import GoDiff.Math.Bits.Tuple
import GoLean.Fmt.ScanAdvance

open GoLean.Fmt

private def hex (data : List Nat) : String :=
  let digits := "0123456789abcdef".toList.toArray
  String.ofList (data.flatMap fun byte => [digits[byte/16]!, digits[byte%16]!])

def main : IO Unit := runTuple fun row => do
  let limit :: length :: raw := row
    | throw (IO.userError "expected fmt format advance input")
  let format := (raw.take length.toNat).map Int.toNat
  let input := (raw.drop length.toNat).map Int.toNat
  let (result, state) := match ssAdvance ⟨input, 0, limit.toNat, false⟩ format with
    | .ok (n, s) => (toString n, s)
    | .error (message, s) => ("err:" ++ message, s)
  return String.intercalate "," [result, toString state.count, hex state.input, toString state.eof]
