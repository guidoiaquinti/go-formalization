import GoLean.Runtime.RawAllocation
import GoDiff.Math.Bits.Tuple

open GoLean.Runtime.RawAllocation

private def views (x : StringViews) : String :=
  s!"{x.stringLength}:{x.sliceLength}:{x.sliceCapacity}:{x.shared}:{x.scratch}"

private def allocation (x : SliceAllocation) : String :=
  s!"{x.length}:{x.capacity}:{x.clearedBytes}"

def main : IO Unit := runTuple fun row => do
  match row with
  | [size, scratch, byteCap, runeCap, header] =>
    let n := size.toNat
    let h := stringStructOf (if header == 0 then none else some (1, n))
    let metadata := h.map (fun (id, len) => s!"{id}:{len}") |>.getD "nil"
    return s!"{views (rawstring n)}|{views (rawstringtmp (scratch != 0) n)}|{allocation (rawbyteslice n byteCap.toNat)}|{allocation (rawruneslice n (runeCap.toNat * 4))}|{metadata}"
  | _ => throw (IO.userError "invalid runtime raw allocation fixture")
