import Init.Data.BitVec.Basic

namespace GoLean.Crypto.Internal.Fips140.Aes

/-- Go 1.27.0 crypto/internal/fips140/aes/aes_asm.go:82–88.
The backends model the generic block state and assembly's separate round and
encryption-schedule arguments. Buffer effects are supplied by the backend. -/
def encryptBlock (accelerated : Bool)
    (generic : α → List (BitVec 8) → List (BitVec 8) → β)
    (assembly : Nat → σ → List (BitVec 8) → List (BitVec 8) → β)
    (expanded : α) (rounds : Nat) (schedule : σ) (dst src : List (BitVec 8)) : β :=
  if accelerated then assembly rounds schedule dst src
  else generic expanded dst src

theorem encryptBlock_generic
    (generic : α → List (BitVec 8) → List (BitVec 8) → β)
    (assembly : Nat → σ → List (BitVec 8) → List (BitVec 8) → β)
    (expanded : α) (rounds : Nat) (schedule : σ) (dst src : List (BitVec 8)) :
    encryptBlock false generic assembly expanded rounds schedule dst src = generic expanded dst src := rfl

theorem encryptBlock_assembly
    (generic : α → List (BitVec 8) → List (BitVec 8) → β)
    (assembly : Nat → σ → List (BitVec 8) → List (BitVec 8) → β)
    (expanded : α) (rounds : Nat) (schedule : σ) (dst src : List (BitVec 8)) :
    encryptBlock true generic assembly expanded rounds schedule dst src = assembly rounds schedule dst src := rfl

/-- Go 1.27.0 crypto/internal/fips140/aes/aes_asm.go:90–96.
The supplied schedule is the decryption schedule. -/
def decryptBlock := @encryptBlock

theorem decryptBlock_generic
    (generic : α → List (BitVec 8) → List (BitVec 8) → β)
    (assembly : Nat → σ → List (BitVec 8) → List (BitVec 8) → β)
    (expanded : α) (rounds : Nat) (schedule : σ) (dst src : List (BitVec 8)) :
    decryptBlock false generic assembly expanded rounds schedule dst src = generic expanded dst src := rfl

theorem decryptBlock_assembly
    (generic : α → List (BitVec 8) → List (BitVec 8) → β)
    (assembly : Nat → σ → List (BitVec 8) → List (BitVec 8) → β)
    (expanded : α) (rounds : Nat) (schedule : σ) (dst src : List (BitVec 8)) :
    decryptBlock true generic assembly expanded rounds schedule dst src = assembly rounds schedule dst src := rfl

end GoLean.Crypto.Internal.Fips140.Aes
