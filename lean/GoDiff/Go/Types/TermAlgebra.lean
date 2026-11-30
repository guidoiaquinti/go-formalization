import GoLean.Go.Types.TermAlgebra
import GoDiff.Math.Bits.Tuple

open GoLean.Go.Types.TermAlgebra

private def types : Array TypeView := #[
  ⟨1,1,"int"⟩, ⟨2,2,"string"⟩, ⟨3,3,"byte"⟩, ⟨3,3,"uint8"⟩,
  ⟨4,1,"p.A"⟩, ⟨5,1,"p.B"⟩, ⟨4,1,"p.Alias"⟩, ⟨6,6,"*int"⟩,
  ⟨6,6,"*int"⟩, ⟨7,7,"*p.A"⟩, ⟨8,6,"p.P"⟩, ⟨1,1,"p.I"⟩]

private def getTerm (i : Nat) : Set :=
  if i == 0 then none
  else if i < 3 then some ⟨i == 2, none⟩
  else some ⟨i % 2 == 0, types[(i - 3) / 2]?⟩

private def index (x y : Nat) : Choice → Nat
  | .empty => 0
  | .left => x
  | .right => y

def main : IO Unit := runTuple fun row => do
  let [a,b,c] := row | throw (IO.userError "invalid term fixture")
  let x := getTerm a.toNat
  let y := getTerm b.toNat
  let selector := index a.toNat b.toNat
  let (u,v) := union x y
  let apart := match x, y with
    | some x, some y =>
      match x.typ, y.typ with
      | some tx, some ty => toString (disjoint x.tilde tx y.tilde ty)
      | _, _ => "-"
    | _, _ => "-"
  let some t := types[c.toNat]? | throw (IO.userError "invalid candidate type")
  return s!"{termString x}|{equal x y}|{selector u},{selector v}|{selector (intersect x y)}|{includes x t}|{subsetOf x y}|{apart}"
