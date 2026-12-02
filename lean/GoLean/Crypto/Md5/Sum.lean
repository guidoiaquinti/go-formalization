import GoLean.Crypto.Md5.BlockGeneric
import GoLean.Crypto.Md5.DigestCheckSum

namespace GoLean.Crypto.Md5

private def wordBytes (word : BitVec 32) : List (BitVec 8) :=
  (GoLean.Encoding.Binary.littlePutUint32 word (List.replicate 4 0)).2

/-- Go 1.27.0 crypto/md5/md5.go:205–210, with FIPS-only mode disabled.
The reset digest writes the message, finalizes its padding, then returns the
four resulting chaining words in little-endian order. Compression uses the
portable Go round schedule for the dispatched blocks. -/
def md5Sum (data : List (BitVec 8)) : List (BitVec 8) :=
  let initial : ChainingWords := ⟨0x67452301, 0xefcdab89, 0x98badcfe, 0x10325476⟩
  let written := digestWrite ⟨List.replicate 64 0, 0, 0⟩ data
  let words := blockGeneric initial written.compressed
  let final := digestCheckSum written.buffer
  let result := blockGeneric words final.compressed
  wordBytes result.a ++ wordBytes result.b ++ wordBytes result.c ++ wordBytes result.d

theorem md5Sum_length (data : List (BitVec 8)) : (md5Sum data).length = 16 := rfl

set_option maxRecDepth 8192 in
set_option maxHeartbeats 1000000 in
theorem md5Sum_empty : md5Sum [] =
    [0xd4, 0x1d, 0x8c, 0xd9, 0x8f, 0x00, 0xb2, 0x04,
      0xe9, 0x80, 0x09, 0x98, 0xec, 0xf8, 0x42, 0x7e] := by
  decide +kernel

end GoLean.Crypto.Md5
