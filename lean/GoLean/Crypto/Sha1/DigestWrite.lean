import GoLean.Crypto.Md5.DigestWrite

namespace GoLean.Crypto.Sha1

/-- Go 1.27.0 crypto/sha1/sha1.go:128–153, with FIPS-only mode and
BoringCrypto disabled. SHA-1 shares the MD5 model's 64-byte buffering
transitions. The trace records complete blocks, independent of compression. -/
def digestWrite (state : Md5.WriteBuffer) (input : List (BitVec 8)) : Md5.DigestWriteResult :=
  Md5.digestWrite state input

theorem digestWrite_count (state : Md5.WriteBuffer) (input : List (BitVec 8)) :
    (digestWrite state input).count = input.length :=
  Md5.digestWrite_count state input

theorem digestWrite_length (state : Md5.WriteBuffer) (input : List (BitVec 8)) :
    (digestWrite state input).buffer.length = state.length + BitVec.ofNat 64 input.length :=
  Md5.digestWrite_length state input

end GoLean.Crypto.Sha1
