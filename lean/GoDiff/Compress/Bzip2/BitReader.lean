import GoDiff.Math.Bits.Tuple
import GoLean.Compress.Bzip2.BitReader

open GoLean.Compress.Bzip2

private def steps (intWidth : Nat) (state : BitReader) : List Int → List String
  | [] => []
  | operation :: rest =>
    let (value, next) :=
      if operation == -1 then
        let (bit, next) := bitReaderReadBit state
        (if bit then "1" else "0", next)
      else if operation < -1 then
        let (value, next) := bitReaderReadBits state ((-operation - 2).toNat) intWidth
        (toString value, next)
      else
        let (value, next) := bitReaderReadBits64 state operation.toNat
        (toString value.toNat, next)
    (value ++ if bitReaderErr next then ":eof" else ":ok") :: steps intWidth next rest

def main : IO Unit := runTuple fun row => do
  let direct :: intWidth :: size :: rest := row | throw (IO.userError "expected stream header")
  let state := newBitReader ((rest.take size.toNat).map Int.toNat) (direct == 1)
  return String.intercalate "|" (("0:" ++ toString state.direct) ::
    steps intWidth.toNat state (rest.drop size.toNat))
