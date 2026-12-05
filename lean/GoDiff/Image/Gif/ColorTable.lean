import GoDiff.Math.Bits.Tuple
import GoLean.Image.Gif.ColorTable

open GoLean.Image.Gif

private def palette : List Int → List PaletteColor
  | tag :: r :: g :: b :: rest =>
    (if tag == 0 then .rgba r.toNat g.toNat b.toNat
      else if tag == 1 then .channels r.toNat g.toNat b.toNat else .missing) :: palette rest
  | _ => []

def main : IO Unit := runTuple fun row => do
  let input :: size :: idx :: changed :: raw := row | throw (IO.userError "expected color table case")
  let colors := palette raw
  let (status, count, bytes) := encodeColorTable (List.replicate (3 * max colors.length
    (if size ≥ 0 && size < 8 then 2 ^ (size.toNat + 1) else 0) + 1) 165) colors size
  let table := bytes.take (3 * colors.length)
  let other := table.zipIdx.map fun (b, i) => if i == 3 * changed.toNat then b ^^^ 255 else b
  let selected := if idx < 0 then none else some idx.toNat
  let same := colorTablesMatch table (if changed < 0 then table else other) colors.length selected
  return s!"{log2 input}|{status}|{count}|{same}|{String.intercalate "," (bytes.map toString)}"
