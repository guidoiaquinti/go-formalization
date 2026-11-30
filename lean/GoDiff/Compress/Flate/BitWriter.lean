import GoLean.Compress.Flate.BitWriter
import GoDiff.Math.Bits.Tuple

open GoLean.Compress.Flate.BitWriter

private def sparse (bytes : Array Nat) : String :=
  s!"{bytes.size}:" ++ String.intercalate "," ((bytes.toList.zipIdx).filterMap fun (v, i) =>
    if v == 0 then none else some s!"{i}={v}")

private def receipt (w : Writer) : String :=
  s!"{w.bits.toNat},{w.nbits.toNat},{w.nbytes},{w.previous},{w.error};{sparse w.buffer};" ++
    String.intercalate "/" (w.writes.map sparse)

def main : IO Unit := runTuple fun row => do
  let bits :: nbits :: nbytes :: previous :: eob :: err :: sink :: value :: width :: code :: length :: eof :: data := row
    | throw (IO.userError "expected flate bit writer fixture")
  let buffer := ((Array.replicate 264 0).set! 0 165).set! 245 90 |>.set! 263 255
  let w : Writer := ⟨← wordInput 64 bits, UInt8.ofNat nbits.toNat, nbytes.toNat, buffer, previous.toNat,
    ← wordInput 32 eob, err.toNat, sink.toNat, []⟩
  let payload := data.toArray.map Int.toNat
  let raw ← wordInput 32 value
  let hcode ← wordInput 32 code
  let length ← wordInput 16 length
  let eof := eof != 0
  let ready := { w with nbits := w.nbits + 48 }
  return String.intercalate "|" <| ([
    write w payload, writeBits w raw (UInt8.ofNat width.toNat), writeCode w hcode, flushBits ready,
    writeBytes w payload, flush w, writeFixedHeader w eof, writeStoredHeader w length eof]).map receipt
