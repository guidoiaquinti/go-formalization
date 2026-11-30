import GoLean.Compress.Flate.BitWriter
import GoLean.Compress.Flate.MatchCodes
import GoLean.Compress.Flate.TokenFields

namespace GoLean.Compress.Flate.TokenWriter

open BitWriter

def lengthBases : Array Nat :=
  #[0, 1, 2, 3, 4, 5, 6, 7, 8, 10, 12, 14, 16, 20, 24, 28, 32, 40, 48, 56, 64, 80, 96,
    112, 128, 160, 192, 224, 255]

private def packedCode (symbol salt : Nat) : HCode :=
  let width := 1 + (symbol * 7 + salt) % 15
  let value := (symbol * 29 + salt * 17) % 2^width
  newHCode (BitVec.ofNat 16 value) (BitVec.ofNat 8 width)

def sampleCodes (salt count : Nat) : Array HCode :=
  (List.range count).toArray.map (fun i => packedCode i salt)

private def emit (w : Writer) (word : HCode) : Except Writer Writer :=
  let filled := w.nbits + UInt8.ofNat (hCodeLen word).toNat
  let shifted := writeCode w word
  if w.error != 0 && filled ≥ 48 && w.nbytes + 6 ≥ 246 then .error shifted
  else .ok shifted

private def extra (w : Writer) (value width : Nat) : Except Writer Writer :=
  emit w (newHCode (BitVec.ofNat 16 value) (BitVec.ofNat 8 width))

private def writeOne (w : Writer) (literals offsets : Array HCode) (t : BitVec 32) :
    Except Writer Writer := do
  if t.toNat < 256 then emit w literals[t.toNat]!
  else
    let len := tokenLength t
    let lenCode := lengthCode (BitVec.ofNat 8 len)
    let off := tokenOffset t
    let offCode := (off / 65536) % 32
    let q ← emit w literals[257 + lenCode]!
    let q ← if lenCode < 8 then pure q
      else extra q (len - lengthBases[lenCode]!) (if lenCode == 28 then 0 else lenCode/4-1)
    let q ← emit q offsets[offCode]!
    if offCode < 4 then pure q
    else
      let width := offCode / 2 - 1
      let base := (2 + offCode % 2) * 2^width
      extra q (off % 65536 - base) width

/-- Go 1.27.0 compress/flate/huffman_bit_writer.go:812.
A failed sink leaves the in-loop counters unpublished if a later chunk
needs flushing. The scratch bytes and earlier writes remain observable. -/
def writeTokens (w : Writer) (tokens : List (BitVec 32)) (literals offsets : Array HCode) : Writer :=
  if w.error != 0 || tokens.isEmpty then w
  else
    let tailIsEob := tokens.getLast? == some 256
    let body := if tailIsEob then tokens.dropLast else tokens
    match body.foldlM (fun q t => writeOne q literals offsets t) w with
    | .error localState => { localState with bits := w.bits, nbits := w.nbits, nbytes := w.nbytes }
    | .ok q => if tailIsEob then writeCode q literals[256]! else q

theorem writeTokens_empty (w : Writer) (literals offsets : Array HCode) :
    writeTokens w [] literals offsets = w := by simp [writeTokens]

theorem writeTokens_sticky (w : Writer) (tokens : List (BitVec 32)) (literals offsets : Array HCode)
    (failed : w.error ≠ 0) : writeTokens w tokens literals offsets = w := by
  simp [writeTokens, failed]

end GoLean.Compress.Flate.TokenWriter
