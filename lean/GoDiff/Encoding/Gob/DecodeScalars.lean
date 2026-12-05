import GoDiff.Math.Bits.Tuple
import GoLean.Encoding.Gob.DecodeScalars

open GoLean.Encoding.Gob

def main : IO Unit := runTuple fun row => do
  let kind :: data := row | throw (IO.userError "incomplete scalar profile")
  let bytes := data.map Int.toNat
  let group := match kind with
    | 0 => [decBool bytes]
    | 1 => [decInt8 bytes 17, decInt16 bytes 17, decInt32 bytes 17, decInt64 bytes]
    | _ => [decUint8 bytes 17, decUint16 bytes 17, decUint32 bytes 17, decUint64 bytes]
  let results ← group.mapM fun result => do
    let some r := result | throw (IO.userError "incomplete canonical scalar")
    return s!"{r.value}:{r.overflowed}:{r.remaining}"
  return String.intercalate "|" results
