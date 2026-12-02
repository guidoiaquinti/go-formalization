import GoLean.Crypto.Sha1.DigestWrite
import GoLean.Encoding.Binary.EndianPut

namespace GoLean.Crypto.Sha1

/-- Padding and final block dispatch in Go 1.27.0 crypto/sha1/sha1.go:163–185
with FIPS-only mode and BoringCrypto disabled. The buffered count agrees
with the length modulo 64. Compression and digest serialization are delegated. -/
def digestCheckSum (state : Md5.WriteBuffer) : Md5.DigestWriteResult :=
  let remainder := state.length.toNat % 64
  let markerAndZeros := if remainder < 56 then 56 - remainder else 120 - remainder
  let encoded := (GoLean.Encoding.Binary.bigPutUint64 (state.length <<< 3)
    (List.replicate 8 0)).2
  digestWrite state ([128] ++ List.replicate (markerAndZeros - 1) 0 ++ encoded)

theorem digestCheckSum_paddingBoundary :
    (digestCheckSum ⟨List.replicate 64 0, 55, 55⟩).count = 9 ∧
    (digestCheckSum ⟨List.replicate 64 0, 56, 56⟩).count = 72 := by decide

end GoLean.Crypto.Sha1
