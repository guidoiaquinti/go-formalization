import Init

namespace GoLean.Math.Big.GCDUpdates

structure EuclidResult where
  nextA : Int
  nextB : Int
  nextR : Int
  nextUa : Int
  nextUb : Int
  quotientScratch : Int
deriving Repr, DecidableEq

def euclidUpdate (a b ua ub : Int) (extended : Bool) : Option EuclidResult :=
  if b == 0 then none
  else
    let q := a.tdiv b
    let r := a.tmod b
    if extended then
      let product := q * ub
      some ⟨b, r, a, ub, ua - product, product⟩
    else some ⟨b, r, a, ua, ub, q⟩

structure LehmerResult where
  nextA : Int
  nextB : Int
  q : Int
  r : Int
  qNegative : Bool
  rNegative : Bool
deriving Repr, DecidableEq

def lehmerUpdate (a b : Int) (u0 u1 v0 v1 : Nat) (even : Bool) : LehmerResult :=
  let q := (if even then -b else b) * Int.ofNat v0
  let r := (if even then -a else a) * Int.ofNat u1
  let aTerm := (if even then a else -a) * Int.ofNat u0
  let bTerm := (if even then b else -b) * Int.ofNat v1
  ⟨aTerm + q, bTerm + r, q, r, (b < 0) != even, (a < 0) != even⟩

theorem euclidUpdate_negative : euclidUpdate (-17) 5 2 (-4) true =
    some ⟨5, -2, -17, -4, -10, 12⟩ := by decide

theorem euclidUpdate_zero (a ua ub : Int) (extended : Bool) :
    euclidUpdate a 0 ua ub extended = none := rfl

theorem lehmerUpdate_even : lehmerUpdate 13 5 1 2 2 5 true =
    ⟨3, -1, -10, -26, true, true⟩ := by decide

theorem lehmerUpdate_zeroScratch : lehmerUpdate 13 5 1 0 0 1 true =
    ⟨13, 5, 0, 0, true, true⟩ := by decide

end GoLean.Math.Big.GCDUpdates
