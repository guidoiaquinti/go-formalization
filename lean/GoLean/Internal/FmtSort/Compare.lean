import GoLean.Cmp.Compare

namespace GoLean.Internal.FmtSort

inductive Key where
  | signed (value : Int)
  | unsigned (value : Nat)
  | floating (value : Float)
  | complex (real imaginary : Float)
  | boolean (value : Bool)
  | bytes (value : List Int)
  | arrayPair (first second : Int)
  | structPair (first second : Int)

private def thenCompare (first second : Int) : Int :=
  if first = 0 then second else first

/-- Modeled branches of Go 1.27.0, src/internal/fmtsort/sort.go:72–137. -/
def compare : Key → Key → Int
  | .signed a, .signed b => Cmp.compareIntegers a b
  | .unsigned a, .unsigned b => Cmp.compareIntegers a b
  | .floating a, .floating b => Cmp.compareFloat64 a b
  | .complex ar ai, .complex br bi =>
    thenCompare (Cmp.compareFloat64 ar br) (Cmp.compareFloat64 ai bi)
  | .boolean a, .boolean b => Cmp.compareIntegers a.toNat b.toNat
  | .bytes a, .bytes b => Cmp.compareBytes a b
  | .arrayPair a b, .arrayPair c d
  | .structPair a b, .structPair c d =>
    thenCompare (Cmp.compareIntegers a c) (Cmp.compareIntegers b d)
  | _, _ => -1

def nilCompare (aNil bNil : Bool) : Int × Bool :=
  if aNil then (if bNil then 0 else -1, true)
  else if bNil then (1, true) else (0, false)

theorem compare_array_first (a b c d : Int) (less : a < c) :
    compare (.arrayPair a b) (.arrayPair c d) = -1 := by
  simp [compare, thenCompare, Cmp.compareIntegers, Cmp.compareOrdered, less]

/-- Identifies the reflected type within the supported key projection. -/
def keyKind : Key → Nat
  | .signed _ => 0
  | .unsigned _ => 1
  | .floating _ => 2
  | .complex _ _ => 3
  | .boolean _ => 4
  | .bytes _ => 5
  | .arrayPair _ _ => 6
  | .structPair _ _ => 7

theorem compare_unlike (a b : Key) (different : keyKind a ≠ keyKind b) :
    compare a b = -1 := by
  cases a <;> cases b <;> simp_all [keyKind, compare]

private theorem compareIntegers_eq (a b : Int) :
    Cmp.compareIntegers a b = Slices.compareInt a b := by
  simp [Cmp.compareIntegers, Cmp.compareOrdered, Slices.compareInt]

theorem compare_signed (a b : Int) :
    compare (.signed a) (.signed b) = Slices.compareInt a b := compareIntegers_eq a b

theorem compare_unsigned (a b : Nat) :
    compare (.unsigned a) (.unsigned b) = if a < b then -1 else if b < a then 1 else 0 := by
  simp [compare, Cmp.compareIntegers, Cmp.compareOrdered]

theorem compare_boolean (a b : Bool) :
    compare (.boolean a) (.boolean b) = if a = b then 0 else if a then 1 else -1 := by
  cases a <;> cases b <;> decide

theorem compare_bytes (a b : List Int) :
    compare (.bytes a) (.bytes b) = if a < b then -1 else if b < a then 1 else 0 := by
  have sign (x y : List Int) : Slices.sliceCompare Slices.compareInt x y < 0 ↔ x < y := by
    induction x generalizing y with
    | nil => cases y <;> simp [Slices.sliceCompare]
    | cons x xs ih =>
      cases y with
      | nil => simp [Slices.sliceCompare]
      | cons y ys =>
        rcases Int.lt_trichotomy x y with h | h | h
        · simp [Slices.sliceCompare, Slices.compareInt, List.cons_lt_cons_iff, h]
        · subst y
          simp [Slices.sliceCompare, Slices.compareInt, ih]
        · simp [Slices.sliceCompare, Slices.compareInt, List.cons_lt_cons_iff, h,
            show ¬ x < y by omega, show x ≠ y by omega]
  simp [compare, Cmp.compareBytes, Cmp.compareOrdered, sign]

/-- Float order treats NaNs as equivalent and puts them before ordinary values. -/
def floatPrecedes (a b : Float) : Bool :=
  Cmp.precedes Float.isNaN (fun x y => decide (x < y)) a b

private def floatOrder (a b : Float) : Int :=
  if floatPrecedes a b then -1 else if floatPrecedes b a then 1 else 0

private theorem compareFloat64_eq (a b : Float) :
    Cmp.compareFloat64 a b = floatOrder a b := by
  cases ha : a.isNaN <;> cases hb : b.isNaN <;>
    simp [Cmp.compareFloat64, Cmp.compareOrdered, floatOrder, floatPrecedes, Cmp.precedes, ha, hb]

theorem compare_floating (a b : Float) :
    compare (.floating a) (.floating b) =
      if floatPrecedes a b then -1 else if floatPrecedes b a then 1 else 0 :=
  compareFloat64_eq a b

theorem compare_complex (ar ai br bi : Float) :
    compare (.complex ar ai) (.complex br bi) =
      if floatPrecedes ar br then -1
      else if floatPrecedes br ar then 1
      else if floatPrecedes ai bi then -1
      else if floatPrecedes bi ai then 1 else 0 := by
  simp only [compare, compareFloat64_eq, thenCompare, floatOrder]
  split <;> simp_all
  split <;> simp_all

private theorem pairOrder (a b c d : Int) :
    thenCompare (Cmp.compareIntegers a c) (Cmp.compareIntegers b d) =
      if a < c ∨ (a = c ∧ b < d) then -1
      else if c < a ∨ (a = c ∧ d < b) then 1 else 0 := by
  rcases Int.lt_trichotomy a c with h | h | h
  · simp [thenCompare, compareIntegers_eq, Slices.compareInt, h]
  · subst c
    simp [thenCompare, compareIntegers_eq, Slices.compareInt]
  · simp [thenCompare, compareIntegers_eq, Slices.compareInt, h, show ¬ a < c by omega,
      show a ≠ c by omega]

theorem compare_array (a b c d : Int) :
    compare (.arrayPair a b) (.arrayPair c d) =
      if a < c ∨ (a = c ∧ b < d) then -1
      else if c < a ∨ (a = c ∧ d < b) then 1 else 0 := pairOrder a b c d

theorem compare_struct (a b c d : Int) :
    compare (.structPair a b) (.structPair c d) =
      if a < c ∨ (a = c ∧ b < d) then -1
      else if c < a ∨ (a = c ∧ d < b) then 1 else 0 := pairOrder a b c d

theorem nilCompare_spec (a b : Bool) :
    nilCompare a b = ((b.toNat : Int) - a.toNat, a || b) := by
  cases a <;> cases b <;> rfl

end GoLean.Internal.FmtSort
