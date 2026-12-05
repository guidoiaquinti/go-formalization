import GoDiff.Math.Bits.Tuple
import GoLean.Image.Jpeg.HuffmanOutput

open GoLean.Image.Jpeg

private def hex (data : List Nat) : String :=
  let digits := "0123456789abcdef".toList.toArray
  String.ofList (data.flatMap fun byte => [digits[byte/16]!, digits[byte%16]!])

def main : IO Unit := runTuple fun row => do
  let [mode, table, run, value, seed, buffered, failure, prefailed] := row
    | throw (IO.userError "expected JPEG Huffman output case")
  let s : MarkerWriter := {
    failure := failure.toNat
    err := prefailed == 1
    bits := BitVec.ofNat 32 ((seed.toNat % 2^buffered.toNat) <<< (32-buffered.toNat))
    buffered := buffered.toNat }
  let result := if mode == 0 then emitHuff s table.toNat value.toNat
                else emitHuffRLE s table.toNat run.toNat value
  return s!"{result.err}|{result.attempts}|{result.bits.toNat}|{result.buffered}|{hex result.bytes}"
