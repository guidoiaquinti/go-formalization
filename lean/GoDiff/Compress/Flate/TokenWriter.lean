import GoLean.Compress.Flate.TokenWriter
import GoDiff.Math.Bits.Tuple

open GoLean.Compress.Flate
open BitWriter TokenWriter

private def sparse (bytes : Array Nat) : String :=
  String.intercalate "," ((bytes.toList.zipIdx).filterMap fun (value, index) =>
    if value == 0 then none else some s!"{index}={value}")

def main : IO Unit := runTuple fun row => do
  let bits :: nbits :: nbytes :: error :: sink :: salt :: tokens := row
    | throw (IO.userError "expected token writer row")
  let words ← tokens.mapM (wordInput 32)
  let buffer := ((Array.replicate 264 0).set! 0 165).set! 245 90 |>.set! 263 255
  let w : Writer := ⟨← wordInput 64 bits, UInt8.ofNat nbits.toNat, nbytes.toNat, buffer,
    19, 0, error.toNat, sink.toNat, []⟩
  let w := writeTokens w words (sampleCodes salt.toNat 289) (sampleCodes (salt.toNat + 1) 32)
  return s!"{w.bits.toNat},{w.nbits.toNat},{w.nbytes},{w.previous},{w.error},{w.sink};{sparse w.buffer};" ++
    String.intercalate "/" (w.writes.map sparse)
