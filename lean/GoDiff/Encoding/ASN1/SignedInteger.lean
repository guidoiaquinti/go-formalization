import GoDiff.Math.Bits.Tuple
import GoLean.Encoding.ASN1.SignedInteger

open GoLean.Encoding.ASN1

private def hex (data : List Nat) : String :=
  let digit (n : Nat) := Char.ofNat (if n < 10 then 48+n else 87+n)
  String.ofList (data.flatMap fun b => [digit (b / 16),digit (b % 16)])

def main : IO Unit := runTuple fun row => do
  let n :: bytes := row | throw (IO.userError "expected integer value and canonical bytes")
  let data := bytes.map Int.toNat
  match checkInteger data, parseInt64 data with
  | .ok (), .ok decoded =>
    return s!"ok {int64EncoderLen n} {hex (int64EncoderEncode n)} {decoded}"
  | .error problem, _ | _, .error problem => throw (IO.userError problem)
