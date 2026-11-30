import GoLean.Math.Big.NatMul
import GoDiff.Math.Bits.Tuple

open GoLean.Math.Big (NatStorage NatStorageResult)
open GoLean.Math.Big.NatMul

def main : IO Unit := runTuple fun row => do
  let [width,z,cap,len,nilFlag,x,m,y,n,c,r,aliased] := row
    | throw (IO.userError "expected multiplication storage and operands")
  let w := width.toNat
  let dst : NatStorage w := ⟨words w cap.toNat z.toNat, len.toNat, nilFlag != 0⟩
  let a := words w m.toNat x.toNat
  let b := words w n.toNat y.toNat
  let code := fun b : Bool => if b then 1 else 0
  let wire := fun (v : NatStorageResult w) =>
    let s := v.slice
    let old := if v.reused then s.backing else dst.backing
    s!"{s.length}:{s.backing.length}:{code s.nilSlice}:{code v.reused}:{pack s.backing}:{pack old}"
  let scalar := mulAddWW dst a (BitVec.ofNat w c.toNat) (BitVec.ofNat w r.toNat)
  let square := natSqr dst a (aliased == 1)
  let product := natMul dst a b (aliased != 0)
  return String.intercalate "|" [wire product, wire square, wire scalar,
    toString (pack (basicMul a b)), toString (pack (basicSqr a))]
