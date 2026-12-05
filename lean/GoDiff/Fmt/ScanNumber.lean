import GoDiff.Math.Bits.Tuple
import GoLean.Fmt.ScanNumber

open GoLean.Fmt

private def hex (data : List Nat) : String :=
  let digits := "0123456789abcdef".toList.toArray
  String.ofList (data.flatMap fun byte => [digits[byte/16]!, digits[byte%16]!])

def main : IO Unit := runTuple fun row => do
  let limit :: already :: length :: allowedLength :: raw := row
    | throw (IO.userError "expected fmt number scan input")
  let bytes := raw.map Int.toNat
  let text := bytes.take length.toNat
  let fields := bytes.drop length.toNat
  let allowed := fields.take allowedLength.toNat
  let token := fields.drop allowedLength.toNat
  let (tag, count, next, remaining, eof) := ssScanNumber allowed text token limit.toNat (already != 0)
  return String.intercalate "," [toString tag, toString count, hex next, hex remaining, toString eof]
