import GoDiff.Math.Bits.Tuple
import GoLean.Compress.Gzip.ReadString

open GoLean.Compress.Gzip

def main : IO Unit := runTuple fun row => do
  let digest :: terminal :: source := row
    | throw (IO.userError "expected initial CRC, terminal error and bytes")
  let result := readString (UInt32.ofNat digest.toNat) (source.map Int.toNat) terminal.toNat
  let render (values : List Nat) := String.intercalate "," (values.map toString)
  return s!"{result.error} {noEOF result.error} {result.consumed} {result.digest.toNat} {render result.text} / {render result.stored}"
