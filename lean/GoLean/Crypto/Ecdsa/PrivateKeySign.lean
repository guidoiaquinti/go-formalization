namespace GoLean.Crypto.Ecdsa

inductive SignHashOption where
  | absent
  | missingHash
  | sized (size : Nat)

/-- Go 1.27.0 crypto/ecdsa/ecdsa.go:323–339. The option tag represents
the result of the initial HashFunc call and, for a known hash, its size.
Delegate outcomes abstract RFC 6979 and ASN.1 signing. -/
def privateKeySign (digestLength : Nat) (randomProvided : Bool) (option : SignHashOption)
    (deterministic randomized : Except String α) : Except String α :=
  let delegated := if randomProvided then randomized else deterministic
  match option with
  | .absent => delegated
  | .missingHash => .error "ecdsa: Sign must be called with a hash, not with crypto.Hash(0)"
  | .sized size =>
    if size = digestLength then delegated
    else .error "ecdsa: hash length does not match hash function"

theorem privateKeySign_missingHash (digestLength : Nat) (randomProvided : Bool)
    (deterministic randomized : Except String α) :
    privateKeySign digestLength randomProvided .missingHash deterministic randomized =
      .error "ecdsa: Sign must be called with a hash, not with crypto.Hash(0)" := rfl

theorem privateKeySign_wrongLength (digestLength size : Nat) (randomProvided : Bool)
    (wrong : size ≠ digestLength) (deterministic randomized : Except String α) :
    privateKeySign digestLength randomProvided (.sized size) deterministic randomized =
      .error "ecdsa: hash length does not match hash function" := by
  simp [privateKeySign, wrong]

theorem privateKeySign_selects (size : Nat) (deterministic randomized : Except String α) :
    privateKeySign size false (.sized size) deterministic randomized = deterministic ∧
    privateKeySign size true (.sized size) deterministic randomized = randomized := by
  simp [privateKeySign]

end GoLean.Crypto.Ecdsa
