import GoLean.Crypto.Internal.Fips140.Ecdh.NewPrivateKey

namespace GoLean.Crypto.Internal.Fips140.Ecdh

inductive GenerationResult where
  | exhausted
  | readError (message : String)
  | panic (message : String)
  | key (scalar point : List (BitVec 8))

/-- Go 1.27.0 crypto/internal/fips140/ecdh/ecdh.go:139–187.
Each item represents a complete read or a reader error. Exhaustion denotes
an unfinished trace. The consistency callback returns a failure message
when the enabled PCT would terminate execution. -/
def generateKey (curve : Nat) (order : List (BitVec 8))
    (baseMult : List (BitVec 8) → Except Unit (List (BitVec 8)))
    (consistency : List (BitVec 8) → List (BitVec 8) → Except String Unit) :
    List (Except String (List (BitVec 8))) → GenerationResult
  | [] => .exhausted
  | .error message :: _ => .readError message
  | .ok (first :: second :: rest) :: remaining =>
    let high := if curve == 521 && (order.headD 0 &&& 0xfe) == 0 then first &&& 1 else first
    let candidate := high :: (second ^^^ 0x42) :: rest
    match newPrivateKey curve order baseMult candidate with
    | .invalid => generateKey curve order baseMult consistency remaining
    | .panic message => .panic message
    | .key _ scalar point =>
      match consistency scalar point with
      | .error message => .panic message
      | .ok () => .key scalar point
  | .ok _ :: _ => .panic "candidate shorter than two bytes"

theorem generateKey_readError (curve : Nat) (order : List (BitVec 8))
    (mul : List (BitVec 8) → Except Unit (List (BitVec 8)))
    (pct : List (BitVec 8) → List (BitVec 8) → Except String Unit)
    (message : String) (rest : List (Except String (List (BitVec 8)))) :
    generateKey curve order mul pct (.error message :: rest) = .readError message := rfl

theorem generateKey_retriesZero (curve : Nat) (order tail : List (BitVec 8))
    (mul : List (BitVec 8) → Except Unit (List (BitVec 8)))
    (pct : List (BitVec 8) → List (BitVec 8) → Except String Unit)
    (remaining : List (Except String (List (BitVec 8)))) (zeros : ∀ b ∈ tail, b = 0) :
    generateKey curve order mul pct (.ok (0 :: 0x42 :: tail) :: remaining) =
      generateKey curve order mul pct remaining := by
  have zero : GoLean.Crypto.Ecdh.isZero (0#8 :: 0#8 :: tail) = true :=
    (GoLean.Crypto.Ecdh.isZero_iff _).2 (by simpa using zeros)
  simp [generateKey, newPrivateKey, zero]

end GoLean.Crypto.Internal.Fips140.Ecdh
