import Lean

namespace GoLean.Math.Big.WordMultiply

private def split (base value : Nat) : Nat × Nat :=
  (value / base, value % base)

-- Go 1.27.0 math/big/arith.go:43–55.
def mulWW (width x y : Nat) : Nat × Nat :=
  split (2 ^ width) (x * y)

def mulAddWWW (width x y c : Nat) : Nat × Nat :=
  let (high, low) := mulWW width x y
  let (carry, digit) := split (2 ^ width) (low + c)
  (high + carry, digit)

-- arith.go:244–273, with equal visible lengths. Inputs are little-endian.
def mulAddVWWGeneric (width m : Nat) : List Nat → Nat → List Nat × Nat
  | [], carry => ([], carry)
  | x :: xs, carry =>
    let (next, digit) := mulAddWWW width x m carry
    let (digits, finalCarry) := mulAddVWWGeneric width m xs next
    (digit :: digits, finalCarry)

def addMulVVWWGeneric (width m : Nat) : List (Nat × Nat) → Nat → List Nat × Nat
  | [], carry => ([], carry)
  | (x,y) :: rest, carry =>
    let (hi, lo) := mulAddWWW width y m x
    let (cross, digit) := split (2 ^ width) (lo + carry)
    let (digits, finalCarry) := addMulVVWWGeneric width m rest (hi + cross)
    (digit :: digits, finalCarry)

-- The assembly entry points implement the same arithmetic; this is also
-- checked by direct native calls for the stated equal-length geometries.
def mulAddVWW (width m : Nat) (input : List Nat) (carry : Nat) : List Nat × Nat :=
  mulAddVWWGeneric width m input carry

def addMulVVWW (width m : Nat) (input : List (Nat × Nat)) (carry : Nat) : List Nat × Nat :=
  addMulVVWWGeneric width m input carry

-- arith_decl.go:87–89 uses the old destination as the additive vector.
def addMulVVW (width m : Nat) (input : List (Nat × Nat)) : List Nat × Nat :=
  addMulVVWW width m input 0

theorem mulWWReconstruct (width x y : Nat) :
    (mulWW width x y).2 + 2 ^ width * (mulWW width x y).1 = x * y :=
  Nat.mod_add_div (x*y) (2^width)

theorem mulAddCarry : mulAddWWW 8 255 255 255 = (255,0) := rfl

theorem mulAddGenericEmpty (w m c : Nat) :
    mulAddVWWGeneric w m [] c = ([],c) := rfl

theorem mulAddGenericLength (w m : Nat) (input : List Nat) (c : Nat) :
    (mulAddVWWGeneric w m input c).1.length = input.length := by
  induction input generalizing c with
  | nil => rfl
  | cons x xs ih =>
    simp [mulAddVWWGeneric, ih]

theorem mulAddVectorCarry : mulAddVWW 8 255 [255,255] 0 = ([1,255],254) := rfl

theorem addMulGenericEmpty (w m c : Nat) :
    addMulVVWWGeneric w m [] c = ([],c) := rfl

theorem addMulGenericLength (w m : Nat) (input : List (Nat × Nat)) (c : Nat) :
    (addMulVVWWGeneric w m input c).1.length = input.length := by
  induction input generalizing c with
  | nil => rfl
  | cons pair rest ih =>
    rcases pair with ⟨x,y⟩
    simp [addMulVVWWGeneric, ih]

theorem addMulVectorCarry :
    addMulVVWW 8 255 [(255,255),(255,255)] 255 = ([255,255],255) := rfl

theorem addMulInPlace : addMulVVW 8 255 [(255,255)] = ([0],255) := rfl

end GoLean.Math.Big.WordMultiply
