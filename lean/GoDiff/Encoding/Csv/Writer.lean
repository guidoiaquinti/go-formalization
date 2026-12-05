import GoDiff.Math.Bits.Tuple
import GoLean.Encoding.Csv.Writer

open GoLean.Encoding.Csv

private def fields : Nat → List Int → List (List Nat)
  | 0, _ => []
  | n+1, size :: rest => (rest.take size.toNat).map Int.toNat :: fields n (rest.drop size.toNat)
  | _, [] => []

def main : IO Unit := runTuple fun row => do
  let comma :: crlf :: fail :: count :: rest := row | throw (IO.userError "expected writer settings")
  let record := fields count.toNat rest
  let writer := {newWriter with comma := comma, crlf := crlf == 1}
  let failure := if fail < 0 then none else some fail.toNat
  let (result, pending) := writerWrite writer record
  let flushed := writerFlush pending failure
  let (allResult, all) := writerWriteAll writer [record, record] failure
  let render := fun b => String.intercalate "," (b.map toString)
  return String.intercalate "|" [result, writerError pending, writerError flushed,
    render flushed.written, allResult, writerError all, render all.written]
