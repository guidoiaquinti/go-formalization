import GoLean.Compress.Flate.BlockSize
import GoDiff.Math.Bits.Tuple

open GoLean.Compress.Flate.BlockSize

private def parseEntries : List Int → Array (BitVec 16) → Array (BitVec 32) →
    IO (Array (BitVec 16) × Array (BitVec 32))
  | [], counts, codes => pure (counts, codes)
  | symbol :: frequency :: code :: rest, counts, codes => do
    if symbol < 0 || symbol ≥ 335 then throw (IO.userError "invalid histogram position")
    let count ← wordInput 16 frequency
    let packed ← wordInput 32 code
    parseEntries rest (counts.set! symbol.toNat count) (codes.set! symbol.toNat packed)
  | _, _, _ => throw (IO.userError "expected histogram triplets")

private def evaluate (width : Nat) (extra : Int) (entries : List Int) : IO String := do
  let (counts, codes) ← parseEntries entries (Array.replicate 335 0) (Array.replicate 335 0)
  let freq := counts.toList
  let packed := codes.toList
  let histogram : Histogram := ⟨freq.take 286, (freq.drop 286).take 30, freq.drop 316⟩
  let encoder : Encoders := ⟨packed.take 286, (packed.drop 286).take 30, packed.drop 316⟩
  let input := BitVec.ofInt width extra
  let (dynamic, entries) := dynamicSize histogram encoder input
  return s!"{(dynamicReuseSize width histogram encoder).toInt} {dynamic.toInt} {entries} {(extraBitSize width histogram).toInt} {(fixedSize histogram input).toInt}"

def main : IO Unit := runTuple fun row => do
  match row with
  | 32 :: extra :: entries => evaluate 32 extra entries
  | 64 :: extra :: entries => evaluate 64 extra entries
  | _ => throw (IO.userError "expected native width, extra bits, and histogram entries")
