import GoLean.Math.Big.FloatState

namespace GoLean.Math.Big.FloatArith

open FloatState (State Magnitude set neg)

structure Result where
  state : State
  failure : Option String := none

private def exact (z : State) (magnitude : Magnitude) (negative : Bool) : State :=
  { z with magnitude, negative, accuracy := 0 }

private def target (z x y : State) : State :=
  if z.precision == 0 then { z with precision := max x.precision y.precision } else z

private def invalid (z : State) (failure : String) : Result :=
  ⟨exact z .zero false, some failure⟩

private def rounded (z : State) (n : Nat) (e : Int) (negative : Bool) : Result :=
  { state := set z ⟨.finite n e, negative, n.log2 + 1, z.mode, 0⟩ false }

private def aligned (negative : Bool) (n : Nat) (e : Int) : Int :=
  let value := Int.ofNat (n * 2^e.toNat)
  if negative then -value else value

private def addSub (z x y : State) (subtract : Bool) : Result :=
  let z := target z x y
  let yNegative := y.negative != subtract
  match x.magnitude, y.magnitude with
  | .finite xm xe, .finite ym ye =>
    let e := min xe ye
    let total := aligned x.negative xm (xe - e) + aligned yNegative ym (ye - e)
    if total == 0 then { state := exact z .zero (z.mode == 4) }
    else rounded z total.natAbs e (total < 0)
  | .infinity, .infinity =>
    if x.negative == yNegative then { state := exact z .infinity x.negative }
    else invalid z (if subtract then "subtraction of infinities with equal signs"
      else "addition of infinities with opposite signs")
  | .zero, .zero => { state := exact z .zero (x.negative && yNegative) }
  | .infinity, _ | _, .zero => { state := set z x false }
  | _, _ => { state := if subtract then neg z y false else set z y false }

def add (z x y : State) : Result := addSub z x y false

def sub (z x y : State) : Result := addSub z x y true

def mul (z x y : State) : Result :=
  let z := target z x y
  let negative := x.negative != y.negative
  match x.magnitude, y.magnitude with
  | .finite xm xe, .finite ym ye => rounded z (xm*ym) (xe+ye) negative
  | .zero, .infinity | .infinity, .zero => invalid z "multiplication of zero with infinity"
  | .infinity, _ | _, .infinity => { state := exact z .infinity negative }
  | _, _ => { state := exact z .zero negative }

private def z : State := ⟨.zero,false,0,4,0⟩
private def one : State := ⟨.finite 1 0,false,64,0,0⟩
private def negativeOne : State := ⟨.finite 1 0,true,64,0,0⟩
private def inf : State := ⟨.infinity,false,53,0,0⟩

theorem add_cancellation : (add z one negativeOne).state.negative = true := rfl
theorem sub_inf : (sub z inf inf).failure = some "subtraction of infinities with equal signs" := rfl
theorem mul_inf_zero : (mul z inf z).failure = some "multiplication of zero with infinity" := rfl

end GoLean.Math.Big.FloatArith
