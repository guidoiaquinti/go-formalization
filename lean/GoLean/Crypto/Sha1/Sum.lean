import GoLean.Crypto.Sha1.BlockGeneric
import GoLean.Crypto.Sha1.DigestCheckSum

namespace GoLean.Crypto.Sha1

private def wordBytes (word : BitVec 32) : List (BitVec 8) :=
  (GoLean.Encoding.Binary.bigPutUint32 word (List.replicate 4 0)).2

/-- Go 1.27.0 crypto/sha1/sha1.go:273–284, with BoringCrypto and FIPS-only
mode disabled. The reset digest writes the message, processes the padding,
and serializes the final chaining words in big-endian order. -/
def sha1Sum (data : List (BitVec 8)) : List (BitVec 8) :=
  let initial : ChainingWords := ⟨0x67452301, 0xefcdab89, 0x98badcfe, 0x10325476, 0xc3d2e1f0⟩
  let written := digestWrite ⟨List.replicate 64 0, 0, 0⟩ data
  let words := blockGeneric initial written.compressed
  let final := digestCheckSum written.buffer
  let result := blockGeneric words final.compressed
  wordBytes result.a ++ wordBytes result.b ++ wordBytes result.c ++ wordBytes result.d ++
    wordBytes result.e

theorem sha1Sum_length (data : List (BitVec 8)) : (sha1Sum data).length = 20 := rfl

set_option maxRecDepth 8192 in
set_option maxHeartbeats 1000000 in
theorem sha1Sum_empty : sha1Sum [] =
    [0xda, 0x39, 0xa3, 0xee, 0x5e, 0x6b, 0x4b, 0x0d, 0x32, 0x55,
      0xbf, 0xef, 0x95, 0x60, 0x18, 0x90, 0xaf, 0xd8, 0x07, 0x09] := by
  decide +kernel

end GoLean.Crypto.Sha1
