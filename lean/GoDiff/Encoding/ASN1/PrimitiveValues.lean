import GoDiff.Math.Bits.Tuple
import GoLean.Encoding.ASN1.OID
import GoLean.Encoding.ASN1.PrimitiveValues

open GoLean.Encoding.ASN1

def main : IO Unit := runTuple fun row => do
  match row with
  | [0,b] => match parseBool [b.toNat] with
    | .ok value => return if value then "true" else "false"
    | .error msg => throw (IO.userError msg)
  | 1 :: n :: offset :: data =>
    match parseBase128Int (data.map Int.toNat) offset.toNat with
    | .ok (value, next) => return s!"{base128IntLength n.toNat} {value} {next}"
    | .error msg => throw (IO.userError msg)
  | _ => throw (IO.userError "incomplete ASN.1 primitive value")
