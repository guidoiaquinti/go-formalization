import Init.Data.BitVec.Basic

namespace GoLean.Crypto.Ecdh

/-- Go 1.27.0 crypto/ecdh/ecdh.go:68–73. The returned bytes have the
same contents as the stored encoding. A missing receiver panics.
The Go fixture checks that the returned slices have independent storage. -/
def publicKeyBytes (encoding : Option (List (BitVec 8))) : Except Unit (List (BitVec 8)) :=
  match encoding with
  | none => .error ()
  | some bytes => .ok bytes

theorem publicKeyBytes_nil : publicKeyBytes none = .error () := rfl

theorem publicKeyBytes_contents (bytes : List (BitVec 8)) :
    publicKeyBytes (some bytes) = .ok bytes := rfl

/-- Go 1.27.0 crypto/ecdh/ecdh.go:139–144 uses a 66-byte buffer.
The returned contents and nil behavior match the public-key method.
The comparison exercises storage independence around the buffer limit. -/
def privateKeyBytes := publicKeyBytes

theorem privateKeyBytes_nil : privateKeyBytes none = .error () := rfl

theorem privateKeyBytes_contents (bytes : List (BitVec 8)) :
    privateKeyBytes (some bytes) = .ok bytes := rfl

end GoLean.Crypto.Ecdh
