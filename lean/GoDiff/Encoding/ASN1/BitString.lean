import GoDiff.Math.Bits.Tuple
import GoLean.Encoding.ASN1.BitString

open GoLean.Encoding.ASN1

private def hex (data : List Nat) : String :=
  let digit (n : Nat) := Char.ofNat (if n < 10 then 48+n else 87+n)
  String.ofList (data.flatMap fun b => [digit (b / 16),digit (b % 16)])

def main : IO Unit := runTuple fun row => do
  let index :: values := row | throw (IO.userError "expected bit index and DER content")
  match parseBitString (values.map Int.toNat) with
  | .error msg => return msg
  | .ok value =>
    let (aligned, shared) := bitStringRightAlign value
    return s!"{value.length}:{hex value.bytes}:{bitStringAt value index}:{hex aligned}:{if shared then 1 else 0}"
