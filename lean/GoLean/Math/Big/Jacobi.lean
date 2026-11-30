namespace GoLean.Math.Big

private def stripTwos (fuel n : Nat) (oddCount : Bool) : Nat × Bool :=
  match fuel with
  | 0 => (n, oddCount)
  | fuel + 1 =>
    if n == 0 || n % 2 == 1 then (n, oddCount)
    else stripTwos fuel (n / 2) (!oddCount)

private def jacobiLoop (fuel a b : Nat) (sign : Int) : Int :=
  match fuel with
  | 0 => 0
  | fuel + 1 =>
    if b == 1 then sign
    else
      let remainder := a % b
      if remainder == 0 then 0
      else
        let (odd, oddCount) := stripTwos (remainder.log2 + 1) remainder false
        let flipTwo := oddCount && (b % 8 == 3 || b % 8 == 5)
        let flipSwap := b % 4 == 3 && odd % 4 == 3
        jacobiLoop fuel b odd (if flipTwo != flipSwap then -sign else sign)

/-- Go 1.27.0 math/big/int.go:1008–1059. Each nonterminal step strictly
    decreases the positive odd denominator, which bounds the recursion. -/
def jacobi (x y : Int) : Except String Int :=
  if y.natAbs % 2 == 0 then
    .error ("big: invalid 2nd argument to Int.Jacobi: need odd integer but got " ++ toString y)
  else
    let b := y.natAbs
    let residue := (x % Int.ofNat b).toNat
    let sign := if x < 0 && y < 0 then -1 else 1
    .ok (jacobiLoop b residue b sign)

theorem jacobi_unit (x : Int) : jacobi x 1 = .ok 1 := by simp [jacobi, jacobiLoop]

theorem jacobi_negative_unit (x : Int) :
    jacobi x (-1) = .ok (if x < 0 then -1 else 1) := by simp [jacobi, jacobiLoop]

theorem jacobi_four : jacobi 2 15 = .ok 1 := rfl

theorem jacobi_non_coprime : jacobi 6 15 = .ok 0 := rfl

end GoLean.Math.Big
