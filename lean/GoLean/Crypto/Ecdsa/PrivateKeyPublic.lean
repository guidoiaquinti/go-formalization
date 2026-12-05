namespace GoLean.Crypto.Ecdsa

inductive PublicKeyInterface where
  | ecdsaPointer (owner : Nat)

/-- Go 1.27.0 crypto/ecdsa/ecdsa.go:211–213. Each owner identifies one
embedded public-key field. Returning it boxes its address into an interface. -/
def privateKeyPublic (owner : Option Nat) : Except Unit PublicKeyInterface :=
  match owner with
  | none => .error ()
  | some id => .ok (.ecdsaPointer id)

theorem privateKeyPublic_embedded (owner : Nat) :
    privateKeyPublic (some owner) = .ok (.ecdsaPointer owner) := rfl

theorem privateKeyPublic_nil :
    privateKeyPublic none = .error () := rfl

end GoLean.Crypto.Ecdsa
