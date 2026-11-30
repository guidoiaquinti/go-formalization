import GoLean.Math.Big.Jacobi
import GoLean.Math.Big.ModSqrtShort

namespace GoLean.Math.Big.ModSqrtTonelli

open WordExponent (powMod)

private def splitTwos : Nat → Nat → Nat → Nat × Nat
  | 0, n, count => (n, count)
  | fuel + 1, n, count =>
    if n % 2 == 0 then splitTwos fuel (n / 2) (count + 1)
    else (n, count)

private def firstNonresidue (p : Nat) : Nat → Nat → Option Nat
  | 0, _ => none
  | fuel + 1, candidate =>
    match GoLean.Math.Big.jacobi (Int.ofNat candidate) (Int.ofNat p) with
    | .ok (-1) => some candidate
    | _ => firstNonresidue p fuel (candidate + 1)

private def squareOrder (p : Nat) : Nat → Nat → Nat → Option Nat
  | 0, value, count => if value == 1 then some count else none
  | fuel + 1, value, count =>
    if value == 1 then some count
    else squareOrder p fuel (value * value % p) (count + 1)

private def updateRoot (p : Nat) : Nat → Nat → Nat → Nat → Nat → Option Nat
  | 0, _, y, b, _ => if b == 1 then some y else none
  | fuel + 1, r, y, b, g => do
    let m ← squareOrder p r b 0
    if m == 0 then return y
    if m >= r then none
    else
      let t := powMod g (2 ^ (r - m - 1)) p
      let nextG := t * t % p
      updateRoot p fuel m (y * t % p) (b * nextG % p) nextG

/-- The direct helper is called with a nonzero quadratic residue and an odd prime. -/
def tonelliShanks (x : Int) (p : Nat) : Option Nat := do
  let (s, e) := splitTwos p.log2 (p - 1) 0
  let n ← firstNonresidue p p 2
  let base := (x % Int.ofNat p).toNat
  updateRoot p e e (powMod base ((s + 1) / 2) p) (powMod base s p) (powMod n s p)

inductive Result where
  | root (value : Nat)
  | noRoot
  | panic (message : String)
  | outsideDomain
deriving Repr, DecidableEq

def modSqrt (x p : Int) : Result :=
  match GoLean.Math.Big.jacobi x p with
  | .error message => .panic message
  | .ok sign =>
    if p <= 1 then .outsideDomain
    else if sign < 0 then .noRoot
    else if sign == 0 then .root 0
    else
      let modulus := p.toNat
      if modulus % 4 == 3 then .root (ModSqrtShort.sqrt3Mod4 x modulus)
      else if modulus % 8 == 5 then .root (ModSqrtShort.sqrt5Mod8 x modulus)
      else match tonelliShanks x modulus with
        | some value => .root value
        | none => .outsideDomain

theorem tonelliShanks_17 : tonelliShanks 4 17 = some 2 := by decide

theorem modSqrt_nonresidue : modSqrt 3 17 = .noRoot := by decide

theorem modSqrt_zero : modSqrt 34 17 = .root 0 := by decide

end GoLean.Math.Big.ModSqrtTonelli
