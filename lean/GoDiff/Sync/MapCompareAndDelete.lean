import GoDiff.Math.Bits.Tuple
import GoLean.Sync.MapLoad

open GoLean.Sync

def main : IO Unit := runTuple fun row => do
  let key :: old :: keys := row | throw (IO.userError "expected key and old value")
  let entries := keys.map (fun stored => (stored, if stored == 0 then 0 else stored + 1))
  let render := fun (result : Bool × List (Int × Int)) =>
    let values := (List.range 5).map fun i =>
      (mapLoad (Int.ofNat i) result.2).map toString |>.getD "-"
    String.intercalate " " (toString result.1 :: values)
  return render (mapCompareAndDelete key old entries) ++ " | " ++
    render (mapCompareAndSwap key old (-2) entries)
