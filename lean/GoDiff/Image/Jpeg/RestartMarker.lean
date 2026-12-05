import GoDiff.Math.Bits.Tuple
import GoLean.Image.Jpeg.RestartMarker

open GoLean.Image.Jpeg

def main : IO Unit := runTuple fun row => do
  let expected :: first :: second :: buffered :: xs := row.map Int.toNat
    | throw (IO.userError "expected JPEG restart marker input")
  let input : ByteInput := ⟨(xs.take buffered).toArray,0,0,xs.drop buffered⟩
  let (result,next) := findRST ⟨⟨input,0,0,0⟩,first,second⟩ expected
  let code := match result with
    | none => 0
    | some .badMarker => 1
    | some (.input .shortInput) => 2
    | some (.input _) => 3
  return String.intercalate " " <|
    [code,next.first,next.second,next.bits.input.cursor,
     next.bits.input.buffer.size,next.bits.input.remaining.length].map toString ++
    next.bits.input.buffer.toList.map toString
