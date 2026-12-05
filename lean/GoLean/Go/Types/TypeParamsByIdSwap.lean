namespace GoLean.Go.Types.TypeParamsByIdSwap

abbrev Slots := Nat → Option Nat

private def write (slots : Slots) (index : Nat) (value : Option Nat) : Slots :=
  fun k => if k = index then value else slots k

def inBounds (length : Nat) (index : Int) : Prop :=
  0 ≤ index ∧ index < Int.ofNat length

instance (length index) : Decidable (inBounds length index) :=
  inferInstanceAs (Decidable (0 ≤ index ∧ index < Int.ofNat length))

def swap (slots : Slots) (length : Nat) (i j : Int) : Bool × Slots :=
  if inBounds length i ∧ inBounds length j then
    let x := slots i.toNat
    let y := slots j.toNat
    (false, write (write slots i.toNat y) j.toNat x)
  else (true, slots)

theorem valid (slots : Slots) (length : Nat) (i j : Int)
    (hi : inBounds length i) (hj : inBounds length j) :
    swap slots length i j =
      (false, fun query =>
        if query = i.toNat then slots j.toNat
        else if query = j.toNat then slots i.toNat else slots query) := by
  simp only [swap, hi, hj, and_self, ite_true]
  congr 1
  funext k
  by_cases same : i.toNat = j.toNat
  · simp [write, same]
  · by_cases atI : k = i.toNat
    · simp [write, atI, same]
    · simp [write, atI]

theorem invalid (slots : Slots) (length : Nat) (i j : Int)
    (bad : ¬ (inBounds length i ∧ inBounds length j)) :
    swap slots length i j = (true, slots) := by
  simp [swap, bad]

end GoLean.Go.Types.TypeParamsByIdSwap
