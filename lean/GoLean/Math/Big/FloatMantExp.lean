import GoLean.Math.Big.FloatState

namespace GoLean.Math.Big.FloatMantExp

open GoLean.Math.Big.FloatState (State)

private def width (sig : Nat) : Int := Int.ofNat (sig.log2 + 1)

/-- Go 1.27.0 math/big/float.go:268–282: return the exponent and optional normalized copy. -/
def mantExp (x : State) (receive : Bool) : Int × Option State :=
  match x.magnitude with
  | .finite sig e =>
    (e + width sig, if receive then some { x with magnitude := .finite sig (-width sig) } else none)
  | _ => (0, if receive then some x else none)

/-- Go 1.27.0 math/big/float.go:284–302 and 321–333.
    The exponent contribution is added as signed int64. -/
def setMantExp (mant : State) (delta : Int) : State :=
  match mant.magnitude with
  | .finite sig e =>
    let target := (BitVec.ofInt 64 (e + width sig + delta)).toInt
    if target < -2147483648 then
      { mant with magnitude := .zero, accuracy := if mant.negative then 1 else -1 }
    else if target > 2147483647 then
      { mant with magnitude := .infinity, accuracy := if mant.negative then -1 else 1 }
    else
      { mant with magnitude := .finite sig (target - width sig), accuracy := 0 }
  | _ => mant

theorem mantExp_query (x : State) : (mantExp x false).2 = none := by
  cases x with
  | mk m n p r a => cases m <;> rfl

theorem setMantExp_overflow_positive :
    (setMantExp ⟨.finite 1 0, false, 17, 1, -1⟩ 2147483647).accuracy = 1 := rfl

theorem setMantExp_infinite (n : Bool) (p m : Nat) (a d : Int) :
    setMantExp ⟨.infinity, n, p, m, a⟩ d = ⟨.infinity, n, p, m, a⟩ := rfl

end GoLean.Math.Big.FloatMantExp
