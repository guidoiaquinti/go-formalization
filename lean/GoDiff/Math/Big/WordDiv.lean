import GoLean.Math.Big.WordDiv
import GoDiff.Math.Bits.Tuple

open GoLean.Math.Big (NatStorage)
open GoLean.Math.Big.WordDiv

private def pack (w : Nat) (items : List (BitVec w)) : Nat :=
  items.foldr (fun low high => low.toNat + 2^w * high) 0

def main : IO Unit := runTuple fun row => do
  let [width,z,cap,len,nilFlag,x,m,d,h,lo] := row | throw (IO.userError "expected word division inputs")
  let w := width.toNat
  let words := fun count (value : Nat) =>
    (List.range count).map fun i => BitVec.ofNat w (value / 2^(w*i))
  let dst : NatStorage w := ⟨words cap.toNat z.toNat,len.toNat,nilFlag != 0⟩
  let src := words m.toNat x.toNat
  let code := fun b : Bool => if b then 1 else 0
  let div := match natDivW dst src d.toNat with
    | .error msg => "panic:" ++ msg
    | .ok (out,r) =>
      let s := out.slice
      let old := if out.reused then s.backing else dst.backing
      s!"{s.length}:{s.backing.length}:{code s.nilSlice}:{code out.reused}:{pack w s.backing}:{pack w old}:{r}"
  if d == 0 then return div
  let recp := reciprocalWord w d.toNat
  let (q,r) := divWW w h.toNat lo.toNat d.toNat recp
  let (v,rem) := divWVW w h.toNat d.toNat src
  return s!"{div}|{natModW w src d.toNat}|{pack w v}:{rem}|{q}:{r}|{recp}"
