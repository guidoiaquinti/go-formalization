import GoLean.Runtime.FloatLogic

namespace GoLean.Runtime.FloatMinMax

open GoLean.Runtime.FloatLogic

private def infinity : Width → Nat
  | .binary32 => 0x7f800000
  | .binary64 => 0x7ff0000000000000

def magnitude (w : Width) (x : BitVec w.bits) : Nat :=
  x.toNat % 2^(w.bits - 1)

def unordered (w : Width) (x : BitVec w.bits) : Bool :=
  magnitude w x > infinity w

/-- Numeric comparison of binary32 or binary64 storage. Infinities order
    with other numbers, NaNs are unordered, and the two zeros compare equal. -/
def less (w : Width) (x y : BitVec w.bits) : Bool :=
  let a := magnitude w x
  let b := magnitude w y
  if unordered w x || unordered w y || (a == 0 && b == 0) then false
  else if x.msb != y.msb then x.msb
  else if x.msb then b < a else a < b

/-- runtime/minmax.go:30–40, preserving the source branch order. -/
def fmin (w : Width) (x y : BitVec w.bits) : BitVec w.bits :=
  if unordered w y || less w y x then y
  else if unordered w x || less w x y || magnitude w x != 0 then x
  else forbits w x y

/-- runtime/minmax.go:42–52, preserving the source branch order. -/
def fmax (w : Width) (x y : BitVec w.bits) : BitVec w.bits :=
  if unordered w y || less w x y then y
  else if unordered w x || less w y x || magnitude w x != 0 then x
  else fandbits w x y

def fmin32 (x y : BitVec 32) := fmin .binary32 x y
def fmin64 (x y : BitVec 64) := fmin .binary64 x y
def fmax32 (x y : BitVec 32) := fmax .binary32 x y
def fmax64 (x y : BitVec 64) := fmax .binary64 x y

theorem fmin_right_nan (w : Width) (x y : BitVec w.bits) (h : unordered w y = true) :
    fmin w x y = y := by simp [fmin, h]

theorem fmax_right_nan (w : Width) (x y : BitVec w.bits) (h : unordered w y = true) :
    fmax w x y = y := by simp [fmax, h]

theorem fmin_zero (w : Width) (x y : BitVec w.bits) (hx : magnitude w x = 0)
    (hy : magnitude w y = 0) : fmin w x y = forbits w x y := by
  cases w <;> simp [fmin, less, unordered, infinity, hx, hy]

theorem fmax_zero (w : Width) (x y : BitVec w.bits) (hx : magnitude w x = 0)
    (hy : magnitude w y = 0) : fmax w x y = fandbits w x y := by
  cases w <;> simp [fmax, less, unordered, infinity, hx, hy]

theorem fmin32_delegates (x y : BitVec 32) : fmin32 x y = fmin .binary32 x y := rfl
theorem fmin64_delegates (x y : BitVec 64) : fmin64 x y = fmin .binary64 x y := rfl
theorem fmax32_delegates (x y : BitVec 32) : fmax32 x y = fmax .binary32 x y := rfl
theorem fmax64_delegates (x y : BitVec 64) : fmax64 x y = fmax .binary64 x y := rfl

end GoLean.Runtime.FloatMinMax
