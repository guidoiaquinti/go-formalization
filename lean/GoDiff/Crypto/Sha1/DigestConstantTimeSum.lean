import GoDiff.Math.Bits.Tuple
import GoLean.Crypto.Sha1.DigestConstantTimeSum

open GoLean.Crypto.Sha1

def main : IO Unit := runTuple fun row => do
  let length :: raw := row | throw (IO.userError "expected message length and bytes")
  let bytes ← raw.mapM (wordInput 8)
  let written := digestWrite ⟨List.replicate 64 0, 0, 0⟩ (bytes.take length.toNat)
  let initial : ChainingWords := ⟨0x67452301, 0xefcdab89, 0x98badcfe, 0x10325476, 0xc3d2e1f0⟩
  let words := blockGeneric initial written.compressed
  let result := digestConstantTimeSum (bytes.drop length.toNat) words written.buffer
  unless decide (result.2.1 = words) &&
    result.2.2.length == written.buffer.length &&
    result.2.2.buffered == written.buffer.buffered &&
    result.2.2.scratch == written.buffer.scratch do
    throw (IO.userError "receiver changed")
  return String.intercalate "," (result.1.map (fun b => toString b.toNat))
