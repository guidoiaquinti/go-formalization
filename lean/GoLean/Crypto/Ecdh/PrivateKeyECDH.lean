namespace GoLean.Crypto.Ecdh

inductive ExchangeOutcome (α : Type) where
  | panic
  | refused (message : String)
  | delegated (result : α)

/-- Go 1.27.0 crypto/ecdh/ecdh.go:131–136. The outer options represent
key presence and the inner options the stored curve interfaces.
The second component records whether the delegate was invoked. -/
def privateKeyECDH (localKey remoteKey : Option (Option Nat)) (delegate : Unit → α) :
    ExchangeOutcome α × Bool :=
  match localKey, remoteKey with
  | some localCurve, some remoteCurve =>
    if localCurve != remoteCurve then
      (.refused "crypto/ecdh: private key and public key curves do not match", false)
    else match localCurve with
      | none => (.panic, false)
      | some _ => (.delegated (delegate ()), true)
  | _, _ => (.panic, false)

theorem privateKeyECDH_mismatch (localCurve remoteCurve : Option Nat)
    (delegate : Unit → α) (different : localCurve ≠ remoteCurve) :
    privateKeyECDH (some localCurve) (some remoteCurve) delegate =
      (.refused "crypto/ecdh: private key and public key curves do not match", false) := by
  simp [privateKeyECDH, different]

theorem privateKeyECDH_forwards (curve : Nat) (delegate : Unit → α) :
    privateKeyECDH (some (some curve)) (some (some curve)) delegate =
      (.delegated (delegate ()), true) := by
  simp [privateKeyECDH]

end GoLean.Crypto.Ecdh
