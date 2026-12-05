import GoDiff.Math.Bits.Tuple
import GoLean.Encoding.ASN1.StringEncoders

open GoLean.Encoding.ASN1

private def hex (data : List Nat) : String :=
  let digit (n : Nat) := Char.ofNat (if n < 10 then 48+n else 87+n)
  String.ofList (data.flatMap fun b => [digit (b / 16),digit (b % 16)])

private def describe (encoded : Except String (List Nat)) : String :=
  match encoded with
  | .error problem => problem
  | .ok data => s!"{data.length}:{hex data}"

def main : IO Unit := runTuple fun row => do
  match row with
  | [0,b,star,amp] => return if isPrintable b.toNat (star == 1) (amp == 1) then "true" else "false"
  | 1 :: bytes =>
    let data := bytes.map Int.toNat
    let utf8 := makeUTF8String data
    return s!"{describe (makeIA5String data)}|{describe (makeNumericString data)}|{describe (makePrintableString data)}|{utf8.length}:{hex utf8}"
  | _ => throw (IO.userError "incomplete ASN.1 string encoding profile")
