namespace GoLean.Math.Big.VectorShift

private def leftWords (base scale : Nat) : Nat → Nat → Nat → Nat × Nat
  | 0, _, carry => (0, carry)
  | n + 1, input, carry =>
    let total := (input % base) * scale + carry
    let (tail,last) := leftWords base scale n (input / base) (total / base)
    (total % base + base * tail, last)

private def rightWords (base scale : Nat) : Nat → Nat → Nat
  | 0, _ => 0
  | n + 1, input =>
    let upper := input / base
    let low := (input % base) / scale + (upper % scale) * (base / scale)
    low + base * rightWords base scale n upper

/-- Go 1.27.0 math/big/arith.go:198–219. The lowest bits of the
    right-aligned return word are the bits shifted out of the high end. -/
def lshVU (width n x shift : Nat) : Nat × Nat :=
  if shift == 0 then (x,0) else leftWords (2^width) (2^shift) n x 0

/-- Go 1.27.0 math/big/arith.go:221–241. The low bits shifted out
    become the most significant bits of the return word. -/
def rshVU (width n x shift : Nat) : Nat × Nat :=
  if shift == 0 then (x,0)
  else if n == 0 then (0,0)
  else
    let scale := 2^shift
    let base := 2^width
    (rightWords base scale n x, (x % scale) * (base / scale))

theorem lshVU_zero (width n x : Nat) : lshVU width n x 0 = (x,0) := rfl
theorem rshVU_zero (width n x : Nat) : rshVU width n x 0 = (x,0) := rfl
theorem lshVU_boundary : lshVU 8 2 32769 1 = (2,1) := rfl
theorem rshVU_boundary : rshVU 8 2 32769 1 = (16384,128) := rfl

end GoLean.Math.Big.VectorShift
