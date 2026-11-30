namespace GoLean.Math.Big.SqrtStorage

structure Buffer where
  length : Nat
  capacity : Nat
  isNil : Bool

/-- Go 1.27.0 math/big/sqrt.go:119–125, with nat.go:56–68.
    The requested precision only controls temporary mantissa storage. -/
def newFloat (width requested : Nat) : Buffer :=
  let length := 2*(requested/width)
  ⟨length, if length == 0 then 0 else length+4, length == 0⟩

structure Constant where
  value : Nat
  precision : Nat
  token : Nat

/-- Go 1.27.0 math/big/sqrt.go:12–22. A first request stores 3 at the
    default binary64 precision; later requests return that same object. -/
def three (cached : Option Constant) (freshToken : Nat) : Constant :=
  cached.getD ⟨3,53,freshToken⟩

theorem newFloat_belowWord (requested : Nat) (h : requested < 64) :
    newFloat 64 requested = ⟨0,0,true⟩ := by
  have z : requested / 64 = 0 := Nat.div_eq_of_lt h
  simp [newFloat,z]

theorem newFloat_oneWord : newFloat 64 64 = ⟨2,6,false⟩ := rfl

theorem three_reused (fresh : Nat) :
    three (some (three none 1)) fresh = three none 1 := rfl

end GoLean.Math.Big.SqrtStorage
