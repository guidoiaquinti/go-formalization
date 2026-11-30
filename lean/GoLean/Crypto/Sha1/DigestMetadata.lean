namespace GoLean.Crypto.Sha1

-- https://github.com/golang/go/blob/go1.27.0/src/crypto/sha1/sha1.go#L24-L28
-- https://github.com/golang/go/blob/go1.27.0/src/crypto/sha1/sha1.go#L124-L126
-- The methods ignore the receiver, including a nil receiver.
def digestSize : Nat := 20
def digestBlockSize : Nat := 64



theorem digestSize_bytes : digestSize = 20 := rfl
theorem digestBlockSize_bytes : digestBlockSize = 64 := rfl


end GoLean.Crypto.Sha1
