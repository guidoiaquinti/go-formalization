import GoLean.Math.Big.WordExponent

namespace GoLean.Crypto.Ecdh

private def p : Nat := 2 ^ 255 - 19
private def add (a b : Nat) : Nat := (a + b) % p
private def sub (a b : Nat) : Nat := (a + p - b) % p
private def mul (a b : Nat) : Nat := (a * b) % p

private structure Projective where
  x : Nat
  z : Nat

private def step (u : Nat) (a b : Projective) : Projective × Projective :=
  let differenceA := sub a.x a.z
  let differenceB := sub b.x b.z
  let sumA := add a.x a.z
  let sumB := add b.x b.z
  let da := mul differenceB sumA
  let cb := mul sumB differenceA
  let bb := mul differenceA differenceA
  let aa := mul sumA sumA
  let e := sub aa bb
  let plus := add da cb
  let minus := sub da cb
  (⟨mul aa bb, mul e (add bb (mul e 121666))⟩,
   ⟨mul plus plus, mul u (mul minus minus)⟩)

private def ladder (u scalar : Nat) : Nat → Bool → Projective → Projective → Projective
  | 0, swapped, a, b => if swapped then b else a
  | pos + 1, swapped, a, b =>
    let bit := scalar.testBit pos
    let (a, b) := if swapped != bit then (b, a) else (a, b)
    let (nextA, nextB) := step u a b
    ladder u scalar pos bit nextA nextB

private def clamp (scalar : Nat) : Nat := scalar % (2 ^ 254) / 8 * 8 + 2 ^ 254

private def affineWord (scalar point pointLen : Nat) : Nat :=
  let u := if pointLen == 32 then (point % (2 ^ 255)) % p else 0
  let result := ladder u (clamp scalar) 255 false ⟨1, 0⟩ ⟨u, 1⟩
  mul result.x (GoLean.Math.Big.WordExponent.powMod result.z (p - 2) p)

/-- Go 1.27.0 crypto/ecdh/x25519.go:91–141. The scalar and point are
little-endian input words. Field operations use canonical residues. A
short scalar is zero-padded by its numeric representation, and a point
with the wrong length leaves the initial field element zero.
The result is the prefix written to the destination. -/
def x25519ScalarMult (scalar point pointLen dstLen : Nat) : List Nat :=
  let result := affineWord scalar point pointLen
  ((List.range 32).map (fun i => (result >>> (8 * i)) % 256)).take dstLen

theorem x25519ScalarMult_destinationLength (scalar point pointLen dstLen : Nat) :
    (x25519ScalarMult scalar point pointLen dstLen).length = min dstLen 32 := by
  simp [x25519ScalarMult]

theorem x25519ScalarMult_invalidPointLength (scalar point pointLen dstLen : Nat)
    (invalid : pointLen ≠ 32) :
    x25519ScalarMult scalar point pointLen dstLen = x25519ScalarMult scalar 0 32 dstLen := by
  simp [x25519ScalarMult, affineWord, invalid]

end GoLean.Crypto.Ecdh
