import GoLean.Compress.Flate.DynamicHeader
import GoDiff.Math.Bits.Tuple

open GoLean.Compress.Flate
open BitWriter DynamicHeader

private def sparse (bytes : Array Nat) : String :=
  String.intercalate "," ((bytes.toList.zipIdx).filterMap fun (v, i) =>
    if v == 0 then none else some s!"{i}={v}")

private def receipt (w : Writer) : String :=
  s!"{w.bits.toNat},{w.nbits.toNat},{w.nbytes},{w.previous},{w.error},{w.sink};{sparse w.buffer};" ++
    String.intercalate "/" (w.writes.map sparse)

private def stateReceipt (s : State) : String :=
  receipt s.core ++ s!";{if s.wroteHuffman then 1 else 0};{s.penalty};" ++
    String.intercalate "," (s.encoderSizes.map toString)

private def pairs : List Int → List (Nat × Nat)
  | symbol :: extra :: tail => (symbol.toNat, extra.toNat) :: pairs tail
  | _ => []

def main : IO Unit := runTuple fun row => do
  let bits :: nbits :: nbytes :: oldSink :: error :: previous :: wrote :: penalty ::
    literals :: offsets :: count :: eof :: newSink :: data := row
      | throw (IO.userError "expected dynamic header fixture")
  let base := newHuffmanBitWriter newSink.toNat
  let bytes := ((Array.replicate 264 0).set! 0 165).set! 245 90 |>.set! 263 255
  let w : Writer := ⟨← wordInput 64 bits, UInt8.ofNat nbits.toNat, nbytes.toNat,
    bytes, previous.toNat, 0, error.toNat, oldSink.toNat, []⟩
  let codes := (data.take 19).toArray.map fun value => BitVec.ofNat 32 value.toNat
  let initial := { base with core := w, wroteHuffman := wrote != 0, penalty := penalty.toNat }
  let header := writeDynamicHeader w literals.toNat offsets.toNat count.toNat (eof != 0) codes (pairs (data.drop 19))
  return String.intercalate "|" [receipt header, stateReceipt base, stateReceipt (reset initial newSink.toNat)]
