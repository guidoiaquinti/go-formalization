import GoLean.Path.Filepath.Match
import GoDiff.Math.Bits.Tuple

open GoLean.Path.Filepath

private def wire (bytes : List Nat) : String := String.intercalate "," (bytes.map toString)

def main : IO Unit := runTuple fun row => do
  let length :: raw := row | throw (IO.userError "expected pattern length and bytes")
  let bytes ← raw.mapM (wordInput 8)
  let pattern := bytes.take length.toNat
  let input := (bytes.drop length.toNat).map BitVec.toNat
  let rawPattern := pattern.map BitVec.toNat
  let (star, chunk, suffix) := scanChunk false pattern
  let (rune, tail, badEsc) := getEsc false rawPattern
  let (rest, matched, badChunk) := matchChunk false rawPattern input
  return s!"{star}:{wire (chunk.map BitVec.toNat)}:{wire (suffix.map BitVec.toNat)} {rune}:{badEsc}:{wire tail} {matched}:{badChunk}:{wire rest}"
