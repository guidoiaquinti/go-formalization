namespace GoLean.Go.Constant

/-- Carrier ranking in Go 1.27.0 src/go/constant/value.go:1040–1115. -/
inductive Carrier where
  | invalid | unknown | boolean | text | small | integer | rational | floating | complex
  deriving DecidableEq, BEq

private def rank : Carrier → Nat
  | .invalid => 0
  | .unknown => 1
  | .boolean | .text => 2
  | .small => 3
  | .integer => 4
  | .rational => 5
  | .floating => 6
  | .complex => 7

structure MatchingOperand where
  carrier : Carrier
  source : Nat
  promoted : Bool
  deriving DecidableEq

/-- For a lower-ranked left argument, retain the original right input when
    promotion exists. The source index identifies the retained value. -/
def matchLower (x y : MatchingOperand) : MatchingOperand × MatchingOperand :=
  let promotable :=
    match x.carrier, y.carrier with
    | .small, .integer | .small, .rational | .small, .floating | .small, .complex
    | .integer, .rational | .integer, .floating | .integer, .complex
    | .rational, .floating | .rational, .complex | .floating, .complex => true
    | _, _ => false
  if promotable then (⟨y.carrier, x.source, true⟩, y) else (x, x)

def matchValues (x y : MatchingOperand) : MatchingOperand × MatchingOperand :=
  if rank x.carrier < rank y.carrier then matchLower x y
  else if rank y.carrier < rank x.carrier then
    let (low, high) := matchLower y x
    (high, low)
  else (x, y)

theorem matchValues_same_carrier (carrier : Carrier) (x y : Nat) :
    matchValues ⟨carrier, x, false⟩ ⟨carrier, y, false⟩ =
    (⟨carrier, x, false⟩, ⟨carrier, y, false⟩) := by
  simp [matchValues]

theorem matchValues_unknown_rational :
    matchValues ⟨.rational, 0, false⟩ ⟨.unknown, 1, false⟩ =
    (⟨.unknown, 1, false⟩, ⟨.unknown, 1, false⟩) := rfl

theorem matchLower_small_complex :
    matchLower ⟨.small, 0, false⟩ ⟨.complex, 1, false⟩ =
    (⟨.complex, 0, true⟩, ⟨.complex, 1, false⟩) := rfl

end GoLean.Go.Constant
