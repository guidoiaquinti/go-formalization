import GoLean.Math.Bits.Arithmetic

namespace GoLean.Crypto.Internal.Fips140.Ecdh

def mismatchedInputs := "crypto/ecdh: internal error: mismatched isLess inputs"

def oversizedInput := "crypto/ecdh: internal error: isLess input too large"

private def loadLE : List (BitVec 8) → BitVec 64
  | [] => 0
  | byte :: rest => BitVec.ofNat 64 byte.toNat ||| (loadLE rest <<< 8)

private def limbs (bytes : List (BitVec 8)) : List (BitVec 64) :=
  let buffer := bytes.reverse ++ List.replicate (72 - bytes.length) 0
  (List.range 9).map fun i => loadLE ((buffer.drop (8 * i)).take 8)

private def finalBorrow : List (BitVec 64) → List (BitVec 64) → Bool → Bool
  | x :: xs, y :: ys, borrow =>
      finalBorrow xs ys (GoLean.Math.Bits.sub64 x y borrow).2
  | _, _, borrow => borrow

/-- Go 1.27.0 crypto/internal/fips140/ecdh/ecdh.go:281–308.
Reverse into a zero-padded buffer, load nine little-endian words, and
carry the unsigned subtraction borrow from low to high. -/
def isLess (a b : List (BitVec 8)) : Except String Bool :=
  if a.length != b.length then .error mismatchedInputs
  else if a.length > 72 then .error oversizedInput
  else .ok (finalBorrow (limbs a) (limbs b) false)

private theorem finalBorrow_self (words : List (BitVec 64)) :
    finalBorrow words words false = false := by
  induction words with
  | nil => rfl
  | cons word rest ih =>
    have step : (GoLean.Math.Bits.sub64 word word false).2 = false := by
      have spec := GoLean.Math.Bits.sub64_spec word word false
      unfold GoLean.Math.Bits.IsDifference at spec
      cases h : (GoLean.Math.Bits.sub64 word word false).2
      · rfl
      · have bound := (GoLean.Math.Bits.sub64 word word false).1.isLt
        simp [h] at spec
        omega
    simpa [finalBorrow, step] using ih

theorem isLess_equal (bytes : List (BitVec 8)) (fits : bytes.length ≤ 72) :
    isLess bytes bytes = .ok false := by
  simp [isLess, Nat.not_lt_of_ge fits, finalBorrow_self]

theorem isLess_mismatch (a b : List (BitVec 8)) (h : a.length ≠ b.length) :
    isLess a b = .error mismatchedInputs := by simp [isLess, h]

end GoLean.Crypto.Internal.Fips140.Ecdh
