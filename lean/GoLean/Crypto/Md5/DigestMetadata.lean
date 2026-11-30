namespace GoLean.Crypto.Md5

-- https://github.com/golang/go/blob/go1.27.0/src/crypto/md5/md5.go#L25-L29
-- https://github.com/golang/go/blob/go1.27.0/src/crypto/md5/md5.go#L122-L124
-- The methods ignore the receiver, including a nil receiver.
def digestSize : Nat := 16
def digestBlockSize : Nat := 64

theorem digestSize_bytes : digestSize = 16 := rfl
theorem digestBlockSize_bytes : digestBlockSize = 64 := rfl


end GoLean.Crypto.Md5
