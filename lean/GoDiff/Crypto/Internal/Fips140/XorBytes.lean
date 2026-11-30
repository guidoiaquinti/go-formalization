import GoLean.Crypto.Internal.Fips140.XorBytes
import GoLean.Strconv.QuoteRune
import GoDiff.Math.Bits.Tuple

open GoLean.Crypto.Internal.Fips140.Alias (Slice)
open GoLean.Crypto.Internal.Fips140.XorBytes (Byte Result)
open GoLean.Crypto.Subtle (xorBytes)

private def view (width arena start count : Int) : Slice :=
  ⟨(width * arena + start).toNat, count.toNat⟩

def main : IO Unit := runTuple fun row => do
  let width :: d :: dStart :: dLen :: x :: xStart :: xLen :: y :: yStart :: yLen :: data := row
    | throw (IO.userError "expected three slice views and backing bytes")
  let cells ← data.mapM (wordInput 8)
  let outcome := xorBytes cells (view width d dStart dLen)
    (view width x xStart xLen) (view width y yStart yLen)
  let (label, storage) := match outcome with
    | .written n after => (toString n, after)
    | .short => ("short", cells)
    | .overlap => ("overlap", cells)
  let bytes := String.ofList (storage.flatMap fun byte =>
    (GoLean.Strconv.QuoteRune.hexDigits 2 byte.toNat).map Char.ofNat)
  return s!"{label} x{bytes}"
