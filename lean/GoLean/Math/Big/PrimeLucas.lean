import GoLean.Math.Big.Jacobi

namespace GoLean.Math.Big.PrimeLucas

inductive Result where
  | probable
  | composite
  | parameterLimit
  | underflow
deriving Repr, DecidableEq

private inductive Parameter where
  | found (p : Nat)
  | decided (result : Result)

private def parameter (n : Nat) : Nat → Nat → Parameter
  | 0, _ => .decided .parameterLimit
  | fuel + 1, p =>
    match GoLean.Math.Big.jacobi (Int.ofNat (p * p - 4)) (Int.ofNat n) with
    | .ok (-1) => .found p
    | .ok 0 => .decided (if n == p + 2 then .probable else .composite)
    | _ =>
      if p == 40 && n.sqrt ^ 2 == n then .decided .composite
      else parameter n fuel (p + 1)

private def splitTwos : Nat → Nat → Nat → Nat × Nat
  | 0, n, shift => (n, shift)
  | fuel + 1, n, shift =>
    if n % 2 == 0 then splitTwos fuel (n / 2) (shift + 1)
    else (n, shift)

private def lucasPair (n p : Nat) : Nat → Nat → Nat × Nat
  | 0, _ => (2 % n, p % n)
  | fuel + 1, index =>
    if index == 0 then (2 % n, p % n)
    else
      let (a, b) := lucasPair n p fuel (index / 2)
      let middle := (a * b + n - p % n) % n
      if index % 2 == 0 then ((a * a + n - 2) % n, middle)
      else (middle, (b * b + n - 2) % n)

private def follow (n : Nat) : Nat → Nat → Result
  | 0, _ => .composite
  | fuel + 1, value =>
    if value == 0 then .probable
    else if value == 2 then .composite
    else if value == 1 then .underflow
    else follow n fuel ((value * value - 2) % n)

def probablyPrimeLucas (n : Nat) : Result :=
  if n <= 1 then .composite
  else if n % 2 == 0 then if n == 2 then .probable else .composite
  else match parameter n 9998 3 with
    | .decided result => result
    | .found p =>
      let (odd, powers) := splitTwos (n + 1).log2 (n + 1) 0
      let (v, nextV) := lucasPair n p (odd.log2 + 1) odd
      if (v == 2 || v == n - 2) && (p * v) % n == (2 * nextV) % n then
        .probable
      else follow n (powers - 1) v

theorem lucas_even : probablyPrimeLucas 20 = .composite := rfl

theorem lucas_prime : probablyPrimeLucas 97 = .probable := by decide

theorem lucas_square : probablyPrimeLucas 1009 = .probable ∧
    probablyPrimeLucas 49 = .composite := by decide

end GoLean.Math.Big.PrimeLucas
