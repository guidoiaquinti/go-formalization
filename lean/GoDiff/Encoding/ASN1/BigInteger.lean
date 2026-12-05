import GoDiff.Math.Bits.Tuple
import GoLean.Encoding.ASN1.BigInteger

open GoLean.Encoding.ASN1

private def hex (data : List Nat) : String :=
  let digit (n : Nat) := Char.ofNat (if n < 10 then 48+n else 87+n)
  String.ofList (data.flatMap fun b => [digit (b / 16),digit (b % 16)])

def main : IO Unit := runTuple fun row => do
  let n :: bytes := row | throw (IO.userError "expected integer value and canonical bytes")
  let data := bytes.map Int.toNat
  let i32 := match parseInt32 data with
    | .ok value => toString value
    | .error problem => problem
  match makeBigInt (some n), parseBigInt data with
  | .ok encoded, .ok decoded =>
    return s!"{encoded.length} {hex encoded} {decoded} {i32}"
  | .error problem, _ | _, .error problem => throw (IO.userError problem)
