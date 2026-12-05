import GoDiff.Math.Bits.Tuple
import GoLean.Internal.Trace.Traceviewer.MMUDetails

open GoLean.Internal.Trace.Traceviewer

def main : IO Unit := runTuple fun row => do
  let fail :: raw := row | throw (IO.userError "missing curve outcome")
  let curve := if fail == 1 then none
    else some fun (duration : Int) (limit : Nat) =>
      if duration ≥ 1000000 && limit > 0 then [⟨1000000, 0⟩] else []
  match mmuHandleDetails [⟨3, 5, 2000000⟩] curve (raw.map Int.toNat) with
  | .dataError => return "500"
  | .invalidWindow => return "400"
  | .links none => return "200|null"
  | .links (some items) => return "200|" ++ String.intercalate "|" (items.map fun (item, url) =>
    s!"{item.time}|{item.utilizationBits}|" ++ String.fromUTF8! ⟨(url.map UInt8.ofNat).toArray⟩)
