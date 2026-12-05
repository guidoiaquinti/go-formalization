import GoDiff.Math.Bits.Tuple
import GoLean.Hash.Crc64.Slicing

open GoLean.Hash.Crc64

def main : IO Unit := runTuple fun row => do
  let format (table : SlicingTable) :=
    (List.finRange 8).flatMap fun layer =>
      (List.finRange 256).map fun index => toString (table layer index).toNat
  let entries ← match row with
    | [0] => pure (format buildSlicing8Tables.1 ++ format buildSlicing8Tables.2)
    | 1 :: words => do
      let words ← words.mapM (wordInput 64)
      if words.length != 256 then throw (IO.userError "expected 256 words")
      let table : Table := fun i => words[i.val]?.getD 0
      pure (format (makeSlicingBy8Table table))
    | _ => throw (IO.userError "expected mode followed by the table words")
  return String.intercalate " " entries
