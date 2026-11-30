import GoLean.Go.Constant.FractionParts
import GoLean.Go.Constant.IntegerOrders

namespace GoLean.Go.Constant

/-- Exact value view for Go 1.27.0 src/go/constant/value.go:1360–1434.
    Mixed numeric promotion is in scope when it preserves exact values. -/
inductive ComparableConstant where
  | unknown
  | boolean (value : Bool)
  | bytes (value : List Nat)
  | real (value : FractionTerms)
  | complex (real imaginary : FractionTerms)

private def orderingSign : Ordering → Int
  | .lt => -1
  | .eq => 0
  | .gt => 1

private def realOrder (a b : FractionTerms) : Int :=
  orderingSign (compare (a.n * Int.ofNat b.d) (b.n * Int.ofNat a.d))

private def byteOrder : List Nat → List Nat → Int
  | [], [] => 0
  | [], _ :: _ => -1
  | _ :: _, [] => 1
  | x :: xs, y :: ys => if x = y then byteOrder xs ys else orderingSign (compare x y)

private def equalOrUnequal (same : Bool) : Comparison → Option Bool
  | .eq => some same
  | .ne => some (!same)
  | _ => none

private def ordered (x : Int) (op : Comparison) : Option Bool :=
  (cmpZero x op).toOption

private def complexEqual (r i s j : FractionTerms) : Bool :=
  realOrder r s == 0 && realOrder i j == 0

def compareConstant (a : ComparableConstant) (op : Comparison) (b : ComparableConstant) :
    Option Bool :=
  match a, b with
  | .unknown, _ | _, .unknown => some false
  | .boolean a, .boolean b => equalOrUnequal (a == b) op
  | .bytes a, .bytes b => ordered (byteOrder a b) op
  | .real a, .real b => ordered (realOrder a b) op
  | .complex r i, .complex s j => equalOrUnequal (complexEqual r i s j) op
  | .real r, .complex s j => equalOrUnequal (complexEqual r ⟨0, 1⟩ s j) op
  | .complex r i, .real s => equalOrUnequal (complexEqual r i s ⟨0, 1⟩) op
  | _, _ => none

theorem compareConstant_unknown (b : ComparableConstant) (op : Comparison) :
    compareConstant .unknown op b = some false := rfl

theorem compareConstant_complex_neq :
    compareConstant (.complex ⟨1,2⟩ ⟨0,1⟩) .ne (.complex ⟨2,4⟩ ⟨1,1⟩) = some true := rfl

theorem compareConstant_raw_byte :
    compareConstant (.bytes [255]) .gt (.bytes [128,1]) = some true := rfl

end GoLean.Go.Constant
