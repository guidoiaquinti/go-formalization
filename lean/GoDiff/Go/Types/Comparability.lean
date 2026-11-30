import GoLean.Go.Types.Comparability
import GoDiff.Math.Bits.Tuple

open GoLean.Go.Types.Comparability

private def graph : Array TypeShape := #[
  .basic false, .basic false, .basic true, .unsupported, .unsupported, .unsupported,
  .pointerOrChan, .pointerOrChan, .array 0, .array 3,
  .record [0,3], .record [3,0], .interface false (.universe false),
  .interface false (.universe true), .interface false .empty, .interface false (.specific [0,3]),
  .interface false (.specific [6,0]), .record [0,3], .unsupported,
  .interface true (.specific [0,3]), .interface true (.universe true), .interface true .empty,
  .interface true (.specific [22]), .array 12, .record [9], .record [], .record [12,0], .array 18]

private def describe (failure : Option Failure) : String :=
  match failure with
  | none => "ok"
  | some .unadorned => "unadorned"
  | some (.structField id) => s!"field:{id}"
  | some (.arrayType id) => s!"array:{id}"
  | some .emptyTypeSet => "empty"
  | some .incomparableTypeSet => "incomparable"

def main : IO Unit := runTuple fun row => do
  let [id, dynamic, mapMode, trues, falses] := row | throw (IO.userError "invalid comparability fixture")
  let ids := List.range graph.size
  let seen := ids.filterMap fun i =>
    if trues.toNat.testBit i then some (i,true)
    else if falses.toNat.testBit i then some (i,false) else none
  let (err, result) := comparableType graph id.toNat (dynamic != 0) seen
  let entries := if mapMode == 0 then "-" else String.ofList (ids.map fun i =>
    match result.lookup i with
    | some true => '1'
    | some false => '0'
    | none => '-')
  return s!"{comparable graph id.toNat}|{describe err}|{entries}"
