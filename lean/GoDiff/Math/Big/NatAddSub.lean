import GoLean.Math.Big.NatAddSub
import GoDiff.Math.Bits.Tuple

open GoLean.Math.Big (NatStorage NatStorageResult)
open GoLean.Math.Big.NatAddSub

def main : IO Unit := runTuple fun row => do
  let [width,z,cap,len,nilFlag,x,m,y,n] := row | throw (IO.userError "expected nat operands")
  let w := width.toNat
  let dst : NatStorage w := ⟨words w cap.toNat z.toNat, len.toNat, nilFlag != 0⟩
  let a := words w m.toNat x.toNat
  let b := words w n.toNat y.toNat
  let code := fun b : Bool => if b then 1 else 0
  let old := fun (r : NatStorageResult w) => magnitude (if r.reused then r.slice.backing else dst.backing)
  let wire := fun (r : NatStorageResult w) =>
    let s := r.slice
    s!"{s.length}:{s.backing.length}:{code s.nilSlice}:{code r.reused}:{magnitude s.backing}:{old r}"
  let difference := natSub dst a b
  return String.intercalate "|" [wire (natAdd dst a b),
    if difference.failed then s!"panic:underflow:{old difference.result}" else wire difference.result,
    wire (addTo dst (a.take dst.length))]
