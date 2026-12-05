import GoDiff.Math.Bits.Tuple
import GoLean.Cmd.Link.Internal.Ld.OutBufStorage

open GoLean.Cmd.Link.Internal.Ld.OutBufStorage

private def bytes (data : List Nat) : String :=
  "[" ++ String.intercalate "," (data.map toString) ++ "]"

def main : IO Unit := runTuple fun row => do
  let [mapLen, heapLen, baseOffset, start, useView, count, realMap] := row
    | throw (IO.userError "expected output storage fixture")
  let mapped := (List.range mapLen.toNat).map (·+10)
  let heap := (List.range heapLen.toNat).map (·+100)
  let base : Storage := ⟨baseOffset, mapped, heap, false⟩
  let v := view base (BitVec.ofInt 64 start)
  let out := if useView = 1 then v else base
  let loc := writeLoc out count
  let copySource := if realMap = 1 || useView = 1 || mapLen = 0 then out
    else {out with heap := []}
  let (status, copied) := copyHeap copySource
  return s!"{v.offset}:{if isMmapped v then 1 else 0}|{loc.status}:{loc.position}:{loc.state.offset}:{bytes loc.state.heap}|{status}:{copied.offset}:{bytes copied.mapped}:{bytes copied.heap}"
