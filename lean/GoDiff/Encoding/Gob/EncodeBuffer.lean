import GoDiff.Math.Bits.Tuple
import GoLean.Encoding.Gob.EncodeBuffer

open GoLean.Encoding.Gob

private def hex (data : List Nat) : String :=
  let digit (n : Nat) := Char.ofNat (if n < 10 then 48+n else 87+n)
  String.ofList (data.flatMap fun b => [digit (b / 16),digit (b % 16)])

def main : IO Unit := runTuple fun row => do
  let u :: i :: firstByte :: split :: raw := row | throw (IO.userError "incomplete encoder buffer trace")
  let bytes := raw.map Int.toNat
  let start := encBufferWriteByte [] firstByte.toNat
  let (written, count) := encBufferWrite start (bytes.take split.toNat)
  let prefixBytes := encBufferWriteString written (bytes.drop split.toNat)
  let withUint := encoderStateEncodeUint prefixBytes u.toNat
  let full := encoderStateEncodeInt withUint i
  let reset := encBufferReset full
  let finish := encBufferWriteByte reset 254
  return s!"{count}:{encBufferLen prefixBytes}:{hex (encBufferBytes prefixBytes)}|{hex (encBufferBytes withUint)}|{encBufferLen full}:{hex (encBufferBytes full)}|{encBufferLen reset}:{hex (encBufferBytes finish)}"
