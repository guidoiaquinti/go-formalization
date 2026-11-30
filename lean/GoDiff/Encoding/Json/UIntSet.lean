import GoDiff.Math.Bits.Tuple
import GoLean.Encoding.Json.UIntSet

open GoLean.Encoding.Json.UIntSet

private def bit (b : Bool) : String := if b then "1" else "0"

def main : IO Unit := runTuple fun row => do
  let [word, bitIndex, low, first, second, initial, index, query] := row |
    throw (IO.userError "expected word, bit index, initial words and set indices")
  let w := word.toNat.toUInt64
  let high := #[first.toNat.toUInt64, second.toNat.toUInt64].extract 0 initial.toNat
  let words := ⟨low.toNat.toUInt64, high⟩
  let i := index.toNat
  let j := query.toNat
  let (fresh, after) := insert words i
  let (again, last) := insert after i
  let state := toString last.low :: ((List.range 10).map fun n => toString (last.high[n]?.getD 0))
  return String.intercalate "|" ([
    bit (has64 w bitIndex.toNat), toString (set64 w bitIndex.toNat),
    bit (has words i), bit (has words j), bit fresh, bit again,
    bit (has last i), bit (has last j)] ++ state)
