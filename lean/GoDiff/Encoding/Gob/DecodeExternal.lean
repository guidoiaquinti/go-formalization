import GoDiff.Math.Bits.Tuple
import GoLean.Encoding.Gob.DecodeExternal

open GoLean.Encoding.Gob

private def hex (data : List Nat) : String :=
  let digit (n : Nat) := Char.ofNat (if n < 10 then 48+n else 87+n)
  String.ofList (data.flatMap fun b => [digit (b / 16),digit (b % 16)])

def main : IO Unit := runTuple fun row => do
  match row with
  | 0 :: kind :: bytes =>
    let some r := decoderDecodeGobDecoder (bytes.map Int.toNat) |
      throw (IO.userError "incomplete canonical callback input")
    return s!"{kind}:{if r.rejected then "reject" else "ok"}:{hex r.bytes}:{r.remaining}"
  | 1 :: registered :: namedOnly :: bytes =>
    let some text := decoderDecodeInterface (bytes.map Int.toNat) (registered == 1) (namedOnly == 1) |
      throw (IO.userError "incomplete canonical interface input")
    return text
  | _ => throw (IO.userError "incomplete external Gob profile")
