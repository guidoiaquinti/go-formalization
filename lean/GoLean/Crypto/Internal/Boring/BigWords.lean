import GoLean.Math.Big.IntMagnitude

namespace GoLean.Crypto.Internal.Boring.BigWords

structure View where
  nil : Bool
  words : List Nat
  capacity : Nat
  shares : Bool
  deriving DecidableEq

/-- The sign of math/big.Int is dropped. Nonempty words are borrowed. -/
def enc (input : Option (List Nat)) : View :=
  match input with
  | none => ⟨true, [], 0, false⟩
  | some limbs => ⟨false, limbs, limbs.length, !limbs.isEmpty⟩

/-- The borrowed word slice is normalized to an unsigned integer. -/
def dec (input : Option (List Nat)) : View :=
  match input with
  | none => ⟨true, [], 0, false⟩
  | some limbs =>
    ⟨false, GoLean.Math.Big.IntMagnitude.setBits limbs, limbs.length, !limbs.isEmpty⟩

theorem enc_nil : enc none = ⟨true, [], 0, false⟩ := rfl

theorem dec_zeroWord : dec (some [0]) = ⟨false, [], 1, true⟩ := rfl

end GoLean.Crypto.Internal.Boring.BigWords
