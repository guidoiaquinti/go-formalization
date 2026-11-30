namespace GoLean.Crypto.Cipher

-- The embedded GCM is unused. Overhead adds the nonce and tag widths.
-- https://github.com/golang/go/blob/go1.27.0/src/crypto/cipher/gcm.go#L19-L20
-- https://github.com/golang/go/blob/go1.27.0/src/crypto/cipher/gcm.go#L101-L111
def randomNonceOverhead : Nat := 12 + 16

theorem randomNonceOverhead_bytes : randomNonceOverhead = 28 := rfl


-- https://github.com/golang/go/blob/go1.27.0/src/crypto/cipher/gcm.go#L101-L107
def randomNonceSize : Nat := 0


theorem randomNonceSize_bytes : randomNonceSize = 0 := rfl


end GoLean.Crypto.Cipher
