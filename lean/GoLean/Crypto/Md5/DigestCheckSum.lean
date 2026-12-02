import GoLean.Crypto.Md5.DigestWrite
import GoLean.Encoding.Binary.EndianPut

namespace GoLean.Crypto.Md5

/-- Padding and final block dispatch in Go 1.27.0 crypto/md5/md5.go:175–195.
The receiver's buffered count agrees with the length modulo 64. Compression
and serialization of the final chaining words are outside this model. -/
def digestCheckSum (state : WriteBuffer) : DigestWriteResult :=
  let zeros := ((55 : BitVec 64) - state.length).toNat % 64
  let bits := state.length <<< 3
  let encoded := (GoLean.Encoding.Binary.littlePutUint64 bits (List.replicate 8 0)).2
  digestWrite state ([128] ++ List.replicate zeros 0 ++ encoded)

theorem digestCheckSum_paddingBoundary :
    (digestCheckSum ⟨List.replicate 64 0, 55, 55⟩).count = 9 ∧
    (digestCheckSum ⟨List.replicate 64 0, 56, 56⟩).count = 72 := by decide

end GoLean.Crypto.Md5
