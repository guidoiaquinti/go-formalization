import GoDiff.Math.Bits.Tuple
import GoLean.Compress.Bzip2.Huffman

open GoLean.Compress.Bzip2

def main : IO Unit := runTuple fun row => do
  let mode :: word :: count :: lengths := row | throw (IO.userError "expected tree case")
  let tree := if mode == 1 then buildHuffmanNode []
    else if mode == 2 then buildHuffmanNode [(0, 0), (0, 1)]
    else newHuffmanTree (lengths.map Int.toNat)
  match tree with
  | .error message => return message
  | .ok tree =>
    let bits := (List.range count.toNat).reverse.map (fun bit => word.toNat.testBit bit)
    let (symbol, used) := huffmanDecode tree bits
    return s!"{symbol}|{used}"
