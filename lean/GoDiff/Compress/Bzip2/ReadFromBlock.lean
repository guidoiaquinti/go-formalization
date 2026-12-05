import GoDiff.Math.Bits.Tuple
import GoLean.Compress.Bzip2.ReadFromBlock

open GoLean.Compress.Bzip2

def main : IO Unit := runTuple fun row => do
  let size :: rest := row | throw (IO.userError "expected input length")
  let bytes := (rest.take size.toNat).reverse.map Int.toNat
  let table := (bytes.zipIdx.map fun (byte, idx) => ((idx - 1) <<< 8) ||| byte).toArray
  let start : RLEState := { position := size.toNat - 1 }
  let (chunks, _) := (rest.drop size.toNat).foldl (fun (chunks, state) capacity =>
    let (bytes, next) := readFromBlock table capacity.toNat state
    (String.intercalate "," (bytes.map toString) :: chunks, next)) (([] : List String), start)
  return String.intercalate "|" chunks.reverse
