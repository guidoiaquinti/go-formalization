import GoDiff.Math.Bits.Tuple
import GoLean.Encoding.ASN1.LeafEncoders

open GoLean.Encoding.ASN1

private def hex (data : List Nat) : String :=
  let digit (n : Nat) := Char.ofNat (if n < 10 then 48+n else 87+n)
  String.ofList (data.flatMap fun b => [digit (b / 16),digit (b % 16)])

def main : IO Unit := runTuple fun row => do
  let op :: extra :: flag :: tail := row | throw (IO.userError "expected operation and destination size")
  let bytes := tail.map Int.toNat
  let value : BitString := ⟨bytes, bytes.length*8-flag.toNat⟩
  let n := if op = 0 then byteEncoderLen flag.toNat
    else if op = 1 then bytesEncoderLen bytes
    else if op = 2 then stringEncoderLen bytes
    else bitStringEncoderLen value
  let dst := List.replicate (n+extra.toNat) 250
  let encoded := if op = 0 then byteEncoderEncode flag.toNat dst
    else if op = 1 then bytesEncoderEncode bytes dst
    else if op = 2 then stringEncoderEncode bytes dst
    else bitStringEncoderEncode value dst
  return s!"{n}:{hex encoded}"
