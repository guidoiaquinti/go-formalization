import GoDiff.Math.Bits.Tuple
import GoLean.Hash.CRC32.Binary

open GoLean.Hash.CRC32

def main : IO Unit := runTuple fun row => do
  match row with
  | crc :: hash :: prefixLength :: bytes =>
    let crc ← wordInput 32 crc
    let hash ← wordInput 32 hash
    let bytes ← bytes.mapM (wordInput 8)
    let (appended, appendError) := appendBinary crc hash (bytes.take prefixLength.toNat)
    let (marshaled, marshalError) := marshalBinary crc hash
    let (code, state) := unmarshalBinary crc hash (bytes.drop prefixLength.toNat)
    let render (values : List (BitVec 8)) := String.intercalate " " (values.map fun b => toString b.toNat)
    return s!"{appendError} {render appended} / {marshalError} {render marshaled} / {code} {state.toNat}"
  | _ => throw (IO.userError "expected CRC, table checksum, prefix length and bytes")
