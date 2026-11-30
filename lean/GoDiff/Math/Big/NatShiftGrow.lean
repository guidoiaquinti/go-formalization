import GoLean.Math.Big.NatShiftGrow
import GoDiff.Math.Bits.Tuple

open GoLean.Math.Big (NatStorage NatStorageResult)
open GoLean.Math.Big.NatShiftGrow

def main : IO Unit := runTuple fun row => do
  let [width,z,cap,len,nilFlag,x,n,shift,i,b,aliased] := row
    | throw (IO.userError "expected nat storage, shift and bit operation arguments")
  let w := width.toNat
  let dst : NatStorage w := ⟨unpack w cap.toNat z.toNat, len.toNat, nilFlag != 0⟩
  let src := unpack w n.toNat x.toNat
  let code := fun b : Bool => if b then 1 else 0
  let wire := fun (r : NatStorageResult w) =>
    let s := r.slice
    let old := if r.reused then s.backing else dst.backing
    s!"{s.length}:{s.backing.length}:{code s.nilSlice}:{code r.reused}:{pack w s.backing}:{pack w old}"
  let sb := match natSetBit dst src i.toNat b.toNat with
    | .error msg => "panic:" ++ msg
    | .ok r => wire r
  return String.intercalate "|" [wire (natLsh dst src shift.toNat (aliased != 0)),
    wire (natRsh dst src shift.toNat (aliased != 0)), sb]
