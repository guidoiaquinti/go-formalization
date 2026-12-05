import GoDiff.Math.Bits.Tuple
import GoLean.Image.Png.ScanlineFilter

open GoLean.Image.Png

private def render (bytes : Array Nat) : String := String.intercalate "," (bytes.toList.map toString)

def main : IO Unit := runTuple fun row => do
  let width :: value :: a :: b :: c :: bpp :: count :: raw := row | throw (IO.userError "expected filter case")
  let current := ((raw.take count.toNat).map Int.toNat).toArray
  let previous := ((raw.drop count.toNat).map Int.toNat).toArray
  let (winner, candidates) := filter current previous bpp.toNat
  let restored := filterPaeth current previous bpp.toNat
  return s!"{abs width.toNat value}|{abs8 a.toNat}|{paeth a.toNat b.toNat c.toNat}|{winner}|{render restored}|{String.intercalate "|" (candidates.toList.map render)}"
