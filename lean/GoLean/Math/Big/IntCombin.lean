import Init.Data.Nat.Sqrt.Lemmas

namespace GoLean.Math.Big.IntCombin

def natMulRange (a b : Nat) : Nat :=
  if a == 0 then 0
  else (List.range (b + 1 - a)).foldl (fun z i => z * (a + i)) 1

def intMulRange (a b : Int) : Int :=
  if b < a then 1
  else if a ≤ 0 && 0 ≤ b then 0
  else
    let magnitude := if a < 0 then natMulRange b.natAbs a.natAbs else natMulRange a.toNat b.toNat
    if a < 0 && (b-a+1).toNat % 2 == 1 then -(Int.ofNat magnitude) else Int.ofNat magnitude

def intBinomial (n k : Int) : Nat :=
  if k < 0 || n < k then 0
  else (List.range (min k (n-k)).toNat).foldl (fun z i => z * (n.toNat-i) / (i+1)) 1

def natSqrt (n : Nat) : Nat := n.sqrt

def intSqrt (n : Int) : Except String Nat :=
  if n < 0 then .error "square root of negative number" else .ok (natSqrt n.toNat)

theorem natMulRange_empty : natMulRange 8 7 = 1 := rfl
theorem intMulRange_negative : intMulRange (-7) (-5) = -210 := rfl
theorem intBinomial_symmetric : intBinomial 9 7 = intBinomial 9 2 := rfl
theorem natSqrt_bounds (n : Nat) :
    natSqrt n * natSqrt n ≤ n ∧ n < (natSqrt n + 1) * (natSqrt n + 1) :=
  ⟨Nat.sqrt_le n,Nat.lt_succ_sqrt n⟩
theorem intSqrt_negative : intSqrt (-1) = .error "square root of negative number" := rfl

end GoLean.Math.Big.IntCombin
