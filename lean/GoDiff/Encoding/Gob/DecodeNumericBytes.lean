import GoDiff.Math.Bits.Tuple
import GoLean.Encoding.Gob.DecodeNumericBytes

open GoLean.Encoding.Gob

private def hex (data : List Nat) : String :=
  let digit (n : Nat) := Char.ofNat (if n < 10 then 48+n else 87+n)
  String.ofList (data.flatMap fun b => [digit (b / 16),digit (b % 16)])

def main : IO Unit := runTuple fun row => do
  let kind :: capacity :: data := row | throw (IO.userError "incomplete numeric/byte profile")
  let payload := data.map Int.toNat
  if kind == 2 then
    let some text := decString payload | throw (IO.userError "incomplete canonical string")
    let some (octets, cap) := decUint8Slice payload capacity.toNat |
      throw (IO.userError "incomplete canonical byte slice")
    return s!"{hex text.bytes}:{text.remaining}|{hex octets.bytes}:{cap}:{octets.remaining}"
  else
    let group := if kind == 0 then [decFloat32 payload 0x3f800000, decFloat64 payload]
      else [decComplex64 payload [0x3f800000,0x40000000], decComplex128 payload]
    let results ← group.mapM fun result => do
      let some r := result | throw (IO.userError "incomplete canonical numeric value")
      return s!"{String.intercalate "," (r.bits.map (fun v => toString v.toNat))}:{r.overflowed}:{r.remaining}"
    return String.intercalate "|" results
