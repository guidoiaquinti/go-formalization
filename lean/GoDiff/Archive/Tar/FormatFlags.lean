import GoDiff.Math.Bits.Tuple
import GoLean.Archive.Tar.FormatFlags

open GoLean.Archive.Tar

def main : IO Unit := runTuple fun row => do
  let width :: flags :: mask :: bytes := row
    | throw (IO.userError "expected tar bit fields and bytes")
  let f ← wordInput width.toNat flags
  let m ← wordInput width.toNat mask
  return s!"{formatString f} | {formatHas f m} | {(formatMayBe f m).toNat} {(formatMayOnlyBe f m).toNat} {(formatMustNotBe f m).toNat} | {isASCII (bytes.map Int.toNat)}"
