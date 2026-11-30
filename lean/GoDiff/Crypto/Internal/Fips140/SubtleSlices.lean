import GoLean.Crypto.Internal.Fips140.SubtleSlices
import GoLean.Strconv.QuoteRune
import GoDiff.Math.Bits.Tuple

open GoLean.Crypto.Subtle

def main : IO Unit := runTuple fun row => do
  let [shared, flag, xStart, xLength, yStart, yLength, leftSize] := row.take 7
    | throw (IO.userError "expected view configuration")
  let cells ← (row.drop 7).mapM (wordInput 8)
  let x := xStart.toNat
  let y := yStart.toNat + (if shared == 1 then 0 else leftSize.toNat)
  let left := (cells.drop x).take xLength.toNat
  let right := (cells.drop y).take yLength.toNat
  let copied := constantTimeCopy (flag == 1) cells x xLength.toNat y yLength.toNat
  let status := if copied.isSome then "ok" else "panic"
  let output := String.ofList ((copied.getD cells).flatMap fun word =>
    (GoLean.Strconv.QuoteRune.hexDigits 2 word.toNat).map Char.ofNat)
  return s!"{constantTimeCompare left right} {status} x{output}"
