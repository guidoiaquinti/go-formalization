import GoDiff.Math.Bits.Tuple
import GoLean.Encoding.Json.Indirect

open GoLean.Encoding.Json.Indirect

private def fixtureView (mode : Nat) (forced : Bool) : View :=
  match mode with
  | 0 => ⟨.root,forced,false,false,0⟩
  | 1 => ⟨.root,forced,true,true,0⟩
  | 2 | 3 => ⟨.rootPointer,forced,false,false,0⟩
  | 4 | 5 => ⟨.rootPointer,forced,true,true,0⟩
  | _ => ⟨.invalid,forced,false,false,0⟩

private def render (s : State) (v : View) : String :=
  let kind := match v.kind with
    | .invalid => "invalid"
    | .root => "root"
    | .leaf => "leaf"
    | .rootPointer => if s.rootPresent then "root pointer" else "nil root"
    | .leafPointer => if s.leafPresent then "leaf pointer" else "nil leaf"
    | .number => "number"
    | .boolean => "boolean"
  s!"{kind}:{v.forced}:{v.addressable}:{v.settable}:{v.value}:{s.rootPresent}:{s.leafPresent}"

def main : IO Unit := runTuple fun row => do
  let mode :: present :: force :: may :: path := row | throw (IO.userError "expected indirection fixture")
  let root := ([0,1,2,5] : List Int).contains mode
  let leaf := root && present != 0
  let s : State := ⟨root,leaf,root,leaf⟩
  let v := fixtureView mode.toNat (force != 0)
  let (st, once) := indirect s v (may != 0)
  let (next, traversed) := fieldByIndex s v (may != 0) (path.map Int.toNat)
  return s!"{render st once}|{render next traversed}"
