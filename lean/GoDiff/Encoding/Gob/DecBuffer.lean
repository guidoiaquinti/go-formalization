import GoDiff.Math.Bits.Tuple
import GoLean.Encoding.Gob.DecBuffer

open GoLean.Encoding.Gob

private def hex (data : List Nat) : String :=
  let digit (n : Nat) := Char.ofNat (if n < 10 then 48+n else 87+n)
  String.ofList (data.flatMap fun b => [digit (b / 16),digit (b % 16)])

def main : IO Unit := runTuple fun row => do
  let readLen :: dropLen :: spare :: data := row | throw (IO.userError "incomplete buffer profile")
  let bytes := data.map Int.toNat
  let initial := decBufferSetBytes ⟨[],0,0⟩ bytes (bytes.length + spare.toNat)
  let (copied, eof, afterRead) := decBufferRead initial readLen.toNat
  let (byte, byteEOF, afterByte) := decBufferReadByte afterRead
  let (status, afterDrop) := match decBufferDrop afterByte dropLen.toNat with
    | .ok b => ("ok",b)
    | .error e => (e,afterByte)
  let reset := decBufferReset afterDrop
  let replacement := decBufferSetBytes reset [255,0] 2
  return s!"{hex copied}:{eof}|{byte}:{byteEOF}|{status}:{decBufferLen afterDrop}:{hex (decBufferBytes afterDrop)}|{decBufferLen reset}:{reset.capacity}|{hex (decBufferBytes replacement)}"
