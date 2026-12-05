namespace GoLean.Crypto.Ecdsa

private def decodeAffineCoordinate (bytes : List Nat) : Nat :=
  bytes.foldl (fun value byte => value * 256 + byte) 0

/-- Go 1.27.0 crypto/ecdsa/ecdsa.go:640–649. The curve supplies bitSize.
The helper splits the bytes without validating the point or the prefix. -/
def pointToAffine (bitSize : Nat) (raw : List Nat) : Except String (Nat × Nat) :=
  if raw = [0] then .error "infinity"
  else
    let width := (bitSize + 7) / 8
    if raw.length < 1 + width then .error "bounds"
    else .ok (decodeAffineCoordinate (raw.tail.take width), decodeAffineCoordinate (raw.tail.drop width))

theorem pointToAffine_infinity (bitSize : Nat) :
    pointToAffine bitSize [0] = .error "infinity" := rfl

theorem pointToAffine_fields (bitSize prefixByte : Nat) (x y : List Nat)
    (width : x.length = (bitSize + 7) / 8) (framed : prefixByte :: (x ++ y) ≠ [0]) :
    pointToAffine bitSize (prefixByte :: (x ++ y)) =
      .ok (decodeAffineCoordinate x, decodeAffineCoordinate y) := by
  have enough : ¬ (prefixByte :: (x ++ y)).length < 1 + (bitSize + 7) / 8 := by
    simp only [List.length_cons, List.length_append]
    omega
  simp only [pointToAffine, framed, ite_false, enough, List.tail_cons]
  rw [← width]
  simp

end GoLean.Crypto.Ecdsa
