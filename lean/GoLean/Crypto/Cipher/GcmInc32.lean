import GoLean.Encoding.Binary.EndianPut
import GoLean.Encoding.Binary.EndianRead

namespace GoLean.Crypto.Cipher

/-- Go 1.27.0 crypto/cipher/gcm.go:347–350. The leading 12 bytes are
kept verbatim. The final four bytes wrap independently as a big-endian word. -/
def gcmInc32 (block : List (BitVec 8)) : List (BitVec 8) :=
  let tail := block.drop 12
  let value := BitVec.ofNat 32 ((GoLean.Encoding.Binary.bigUint32 tail).getD 0)
  block.take 12 ++ (GoLean.Encoding.Binary.bigPutUint32 (value + 1) tail).2

theorem gcmInc32_wrap :
    gcmInc32 (List.replicate 12 0xa5 ++ List.replicate 4 0xff) =
      List.replicate 12 0xa5 ++ List.replicate 4 0 := by decide

end GoLean.Crypto.Cipher
