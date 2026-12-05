import GoDiff.Math.Bits.Tuple
import GoLean.Encoding.ASN1.StringDecoders

open GoLean.Encoding.ASN1

private def hex (data : List Nat) : String :=
  let digit (n : Nat) := Char.ofNat (if n < 10 then 48+n else 87+n)
  String.ofList (data.flatMap fun b => [digit (b / 16),digit (b % 16)])

def main : IO Unit := runTuple fun row => do
  let op :: width :: tail := row | throw (IO.userError "expected operation and native width")
  let bytes := tail.map Int.toNat
  let result := if op = 0 then parseIA5String bytes
    else if op = 1 then parseNumericString bytes
    else if op = 2 then parsePrintableString bytes
    else if op = 3 then parseUTF8String width.toNat bytes
    else if op = 4 then .ok (parseT61String bytes)
    else parseBMPString bytes
  match result with
  | .ok output => return s!"{output.length}:{hex output}"
  | .error msg => throw (IO.userError msg)
