namespace GoLean.Crypto.Internal.Fips140.Ecdh

structure KeyByteSlice where
  bytes : List (BitVec 8)
  capacity : Nat
  storage : Nat

/-- Go 1.27.0 crypto/internal/fips140/ecdh/ecdh.go:25–32 returns
the stored slice descriptor. Outer none is a nil receiver, inner none
a nil slice. Storage identifies the backing array and offset. -/
def privateKeyBytes (key : Option (Option KeyByteSlice)) : Except Unit (Option KeyByteSlice) :=
  match key with
  | none => .error ()
  | some scalar => .ok scalar

theorem privateKeyBytes_preservesSlice (scalar : Option KeyByteSlice) :
    privateKeyBytes (some scalar) = .ok scalar := rfl

theorem privateKeyBytes_nilReceiver : privateKeyBytes none = .error () := rfl

/-- Go 1.27.0 crypto/internal/fips140/ecdh/ecdh.go:38–45 projects the
public encoding field with the same slice semantics as the private accessor. -/
def publicKeyBytes := privateKeyBytes

theorem publicKeyBytes_preservesSlice (encoding : Option KeyByteSlice) :
    publicKeyBytes (some encoding) = .ok encoding := rfl

theorem publicKeyBytes_nilReceiver : publicKeyBytes none = .error () := rfl

end GoLean.Crypto.Internal.Fips140.Ecdh
