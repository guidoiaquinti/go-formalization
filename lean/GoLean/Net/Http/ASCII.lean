namespace GoLean.Net.Http.ASCII

def isASCII (bytes : List Nat) : Bool := bytes.all fun b => b < 128

def isPrint (bytes : List Nat) : Bool := bytes.all fun b => 32 ≤ b && b ≤ 126

def lower (b : Nat) : Nat := if 65 ≤ b ∧ b ≤ 90 then b + 32 else b

theorem isASCII_spec (bytes : List Nat) :
    isASCII bytes = true ↔ ∀ b ∈ bytes, b < 128 := by
  simp [isASCII, List.all_eq_true]

theorem isPrint_spec (bytes : List Nat) :
    isPrint bytes = true ↔ ∀ b ∈ bytes, 32 ≤ b ∧ b ≤ 126 := by
  simp [isPrint, List.all_eq_true]

theorem lower_spec (b : Nat) :
    lower b = (if 65 ≤ b ∧ b ≤ 90 then b + 32 else b) := rfl

def equalFold (left right : List Nat) : Bool := left.map lower == right.map lower

def toLower (bytes : List Nat) : Option (List Nat) :=
  if isPrint bytes then some (bytes.map lower) else none

theorem equalFold_refl (bytes : List Nat) : equalFold bytes bytes = true := by
  simp [equalFold]

theorem toLower_rejects (bytes : List Nat) (invalid : isPrint bytes = false) :
    toLower bytes = none := by simp [toLower, invalid]

end GoLean.Net.Http.ASCII
