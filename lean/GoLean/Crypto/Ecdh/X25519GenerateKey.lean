namespace GoLean.Crypto.Ecdh

inductive X25519Reader where
  | system
  | custom

/-- Go 1.27.0 crypto/ecdh/x25519.go:37–47 rejects strict FIPS mode,
then selects a reader and requests exactly 32 bytes before construction.
The supplied read and constructor represent the delegated operations. -/
def x25519GenerateKey (enforced customEnabled : Bool)
    (readFull : X25519Reader → Nat → Except String α)
    (construct : α → Except String β) : Except String β :=
  if enforced then .error "crypto/ecdh: use of X25519 is not allowed in FIPS 140-only mode"
  else (readFull (if customEnabled then .custom else .system) 32).bind construct

theorem x25519GenerateKey_enforcement
    (customEnabled : Bool) (readFull : X25519Reader → Nat → Except String α)
    (construct : α → Except String β) :
    x25519GenerateKey true customEnabled readFull construct =
      .error "crypto/ecdh: use of X25519 is not allowed in FIPS 140-only mode" := rfl

theorem x25519GenerateKey_readError (customEnabled : Bool)
    (readFull : X25519Reader → Nat → Except String α)
    (construct : α → Except String β) (message : String)
    (failed : readFull (if customEnabled then .custom else .system) 32 = .error message) :
    x25519GenerateKey false customEnabled readFull construct = .error message := by
  simp [x25519GenerateKey, failed, Except.bind]

end GoLean.Crypto.Ecdh
