namespace GoLean.Crypto.Des

/-- Go 1.27.0 crypto/des/cipher.go:17,45 returns the DES block size
without inspecting the receiver. The argument records receiver presence. -/
def desCipherBlockSize (_ : Bool) : Nat := 8

theorem desCipherBlockSize_bytes (present : Bool) : desCipherBlockSize present = 8 := rfl

/-- Go 1.27.0 crypto/des/cipher.go:17,95 returns the same block size
without reading any of the three DES cipher states. -/
def tripleDESCipherBlockSize := desCipherBlockSize

theorem tripleDESCipherBlockSize_bytes (present : Bool) :
    tripleDESCipherBlockSize present = 8 := rfl

end GoLean.Crypto.Des
