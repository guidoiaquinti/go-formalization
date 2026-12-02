namespace GoLean.Crypto.Internal.Fips140.Aes.Gcm

/-- Go 1.27.0 crypto/internal/fips140/aes/gcm/gcm_nonces.go:97 and
gcm.go:52. The method reads no receiver fields. -/
def counterNonceSize (_ : Option α) : Nat := 12

theorem counterNonceSize_bytes (receiver : Option α) :
    counterNonceSize receiver = 12 := rfl

/-- Go 1.27.0 crypto/internal/fips140/aes/gcm/gcm_nonces.go:99 and
gcm.go:50. The method reads no receiver fields. -/
def counterNonceOverhead (_ : Option α) : Nat := 16

theorem counterNonceOverhead_bytes (receiver : Option α) :
    counterNonceOverhead receiver = 16 := rfl

/-- Go 1.27.0 crypto/internal/fips140/aes/gcm/gcm_nonces.go:242.
The XOR-counter variant uses the same fixed size. -/
def xorCounterNonceSize := @counterNonceSize

theorem xorCounterNonceSize_bytes (receiver : Option α) :
    xorCounterNonceSize receiver = 12 := rfl

/-- Go 1.27.0 crypto/internal/fips140/aes/gcm/gcm_nonces.go:244.
The XOR-counter variant uses the same fixed tag size. -/
def xorCounterNonceOverhead := @counterNonceOverhead

theorem xorCounterNonceOverhead_bytes (receiver : Option α) :
    xorCounterNonceOverhead receiver = 16 := rfl

end GoLean.Crypto.Internal.Fips140.Aes.Gcm
