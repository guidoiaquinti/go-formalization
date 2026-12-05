import GoDiff.Math.Bits.Tuple
import GoLean.Regexp.Metadata

open GoLean.Regexp

private def flag (value : Bool) : Nat := if value then 1 else 0
private def names (data : Option (List Nat)) (capacity : Nat) : String :=
  match data with
  | none => "nil"
  | some xs => s!"{capacity}:[{String.intercalate "," (xs.map toString)}]"

private def render (m : Metadata) : String :=
  s!"{m.captures} {names m.names m.nameCapacity} {m.prefixID} {flag m.complete} {flag m.longest}"

private def observe {α : Type} (outcome : Except Unit α) (showValue : α → String) : String :=
  match outcome with
  | .error _ => "panic"
  | .ok value => showValue value

def main : IO Unit := runTuple fun row => do
  let nilReceiver :: captures :: capacity :: prefixID :: complete :: longest :: query :: nameIDs := row
    | throw (IO.userError "expected regexp metadata fixture")
  let state : Metadata := ⟨captures.toNat,
    if capacity < 0 then none else some (nameIDs.map Int.toNat), capacity.toNat, prefixID.toNat,
    complete = 1, longest = 1⟩
  let m := if nilReceiver = 1 then none else some state
  return String.intercalate " | " [observe (regexpCopy m) render, observe (regexpLongest m) render,
    observe (regexpNumSubexp m) toString, observe (regexpSubexpNames m) (fun (xs, cap) => names xs cap),
    observe (regexpSubexpIndex m query.toNat) toString,
    observe (regexpLiteralPrefix m) (fun (id, full) => s!"{id} {flag full}")]
