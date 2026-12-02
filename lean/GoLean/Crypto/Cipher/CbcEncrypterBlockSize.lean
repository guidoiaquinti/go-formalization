namespace GoLean.Crypto.Cipher

/-- Go 1.27.0 crypto/cipher/cbc.go:77. The option represents a nil
receiver or its cached native integer field. -/
def cbcEncrypterBlockSize (cached : Option Int) : Except Unit Int :=
  match cached with
  | none => .error ()
  | some size => .ok size

theorem cbcEncrypterBlockSize_cached (size : Int) :
    cbcEncrypterBlockSize (some size) = .ok size := rfl

theorem cbcEncrypterBlockSize_nil : cbcEncrypterBlockSize none = .error () := rfl

/-- Go 1.27.0 crypto/cipher/cbc.go:156 reads the same cached field for
the decrypter receiver. -/
def cbcDecrypterBlockSize := cbcEncrypterBlockSize

theorem cbcDecrypterBlockSize_cached (size : Int) :
    cbcDecrypterBlockSize (some size) = .ok size := rfl

theorem cbcDecrypterBlockSize_nil : cbcDecrypterBlockSize none = .error () := rfl

end GoLean.Crypto.Cipher
