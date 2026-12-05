import GoDiff.Math.Bits.Tuple
import GoLean.Internal.Sync.HashTrieMapRange

open GoLean.Internal.Sync

def main : IO Unit := runTuple fun row => do
  let 0 :: values := row | throw (IO.userError "expected iterator profile")
  let iterate := hashTrieMapAll (fun state : Option Int =>
    match state with
    | none => .empty
    | some value => .chain [value]) (fun _ => (.ok true : Except Unit Bool))
  let snapshots := values.map fun value => (iterate (if value == -1 then none else some value)).1
  return String.intercalate " " (snapshots.map fun values =>
    match values with
    | [] => "-"
    | _ => String.intercalate "," (values.map toString))
