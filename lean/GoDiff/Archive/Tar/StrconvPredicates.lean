import GoDiff.Math.Bits.Tuple
import GoLean.Archive.Tar.StrconvPredicates

open GoLean.Archive.Tar

def main : IO Unit := runTuple fun row => do
  let width :: n :: x :: payload := row | throw (IO.userError "expected tar width and bytes")
  let bytes := payload.map Int.toNat
  let filtered := String.intercalate "," ((toASCII bytes).map toString)
  return s!"{fitsInBase256 width.toNat n x} | {fitsInOctal width.toNat n x} | {hasNUL bytes} | [{filtered}]"
