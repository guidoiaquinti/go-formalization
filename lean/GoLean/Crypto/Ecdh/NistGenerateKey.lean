namespace GoLean.Crypto.Ecdh

inductive NistGenerationReader where
  | system
  | caller

def nistReaderError : String :=
  "crypto/ecdh: only crypto/rand.Reader is allowed in FIPS 140-only mode"

/-- Go 1.27.0 crypto/ecdh/nist.go:29–82. A backend pair represents the
private and public representations. Obtaining the Boring public key is
fallible, so it remains a separate operation. -/
def nistGenerateKey {α β : Type} (boring enforced custom inputDefault : Bool)
    (generate : NistGenerationReader → Except String (α × α))
    (boringGenerate : Unit → Except String β)
    (boringImport : α → Except String β)
    (boringPublic : β → Except String β) :
    Except String (Option (α × α) × Option (β × β)) := do
  if boring && inputDefault then
    let privateKey ← boringGenerate ()
    let publicKey ← boringPublic privateKey
    return (none, some (privateKey, publicKey))
  else
    let useCaller := custom && !inputDefault
    if enforced && useCaller then
      throw nistReaderError
    else
      let keys ← generate (if useCaller then .caller else .system)
      if boring then
        let privateKey ← boringImport keys.1
        let publicKey ← boringPublic privateKey
        return (some keys, some (privateKey, publicKey))
      else
        return (some keys, none)

theorem nistGenerateKey_rejectsCaller
    (boring : Bool) (generate : NistGenerationReader → Except String (α × α))
    (boringGenerate : Unit → Except String β) (boringImport : α → Except String β)
    (boringPublic : β → Except String β) :
    nistGenerateKey boring true true false generate boringGenerate boringImport boringPublic =
      .error nistReaderError := by cases boring <;> rfl

theorem nistGenerateKey_nativeSystem
    (enforced inputDefault : Bool) (generate : NistGenerationReader → Except String (α × α))
    (boringGenerate : Unit → Except String β) (boringImport : α → Except String β)
    (boringPublic : β → Except String β) (keys : α × α)
    (success : generate .system = .ok keys) :
    nistGenerateKey false enforced false inputDefault generate boringGenerate boringImport boringPublic =
      .ok (some keys, none) := by
  cases enforced <;> cases inputDefault <;> simp [nistGenerateKey, success] <;> rfl

end GoLean.Crypto.Ecdh
