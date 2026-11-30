import GoLean.Math.Big.NatScalar
import GoDiff.Math.Bits.Tuple

open GoLean.Math.Big (NatStorage)
open GoLean.Math.Big.NatScalar
open GoLean.Math.Big.NatMul (words pack)

def main : IO Unit := runTuple fun row => do
  let [width,x,n,z,cap,len,nilFlag,neg,fneg,factor,base,pbase,exp] := row
    | throw (IO.userError "expected scalar and source words")
  let w := width.toNat
  let x := words w n.toNat x.toNat
  let dst : NatStorage w := ⟨words w cap.toNat z.toNat,len.toNat,nilFlag != 0⟩
  let (m,k) := maxPow w base.toNat
  let (r,negative) := mulW dst x (neg != 0) (fneg != 0) (BitVec.ofNat w factor.toNat)
  let s := r.slice
  let old := if r.reused then s.backing else dst.backing
  let code := fun b : Bool => if b then 1 else 0
  return s!"{m}:{k}|{pow w pbase.toNat exp}|{s.length}:{s.backing.length}:{code s.nilSlice}:{code r.reused}:{pack s.backing}:{pack old}:{code negative}|{natString x}"
