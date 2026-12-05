import GoLean.Slices.Compare

namespace GoLean.Cmp

/-- The NaN checks precede both comparisons, mirroring Go's generic implementation. -/
def compareOrdered {α : Type} (isNaN : α → Bool) (lt : α → α → Bool) (x y : α) : Int :=
  let xNaN := isNaN x
  let yNaN := isNaN y
  if xNaN then
    if yNaN then 0 else -1
  else if yNaN then 1
  else if lt x y then -1
  else if lt y x then 1
  else 0

/-- Strict precedence when NaNs form a single equivalence class below ordinary values. -/
def precedes {α : Type} (isNaN : α → Bool) (lt : α → α → Bool) (x y : α) : Bool :=
  if isNaN y then false else isNaN x || lt x y

theorem compareOrdered_spec {α : Type} (isNaN : α → Bool) (lt : α → α → Bool)
    (x y : α) (asym : lt x y = true → lt y x = false) :
    (compareOrdered isNaN lt x y = -1 ↔ precedes isNaN lt x y = true) ∧
    (compareOrdered isNaN lt x y = 1 ↔ precedes isNaN lt y x = true) ∧
    (compareOrdered isNaN lt x y = 0 ↔
      precedes isNaN lt x y = false ∧ precedes isNaN lt y x = false) := by
  cases hx : isNaN x <;> cases hy : isNaN y <;>
    cases hxy : lt x y <;> cases hyx : lt y x <;>
    simp_all [compareOrdered, precedes]

def compareIntegers (x y : Int) : Int :=
  compareOrdered (fun _ => false) (fun a b => decide (a < b)) x y

def compareBytes (x y : List Int) : Int :=
  compareOrdered (fun _ => false)
    (fun a b => decide (Slices.sliceCompare Slices.compareInt a b < 0)) x y

def compareFloat32 (x y : Float32) : Int :=
  compareOrdered Float32.isNaN (fun a b => decide (a < b)) x y

def compareFloat64 (x y : Float) : Int :=
  compareOrdered Float.isNaN (fun a b => decide (a < b)) x y

end GoLean.Cmp
