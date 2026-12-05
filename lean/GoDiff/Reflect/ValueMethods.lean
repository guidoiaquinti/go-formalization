import GoDiff.Math.Bits.Tuple
import GoLean.Reflect.ValueMethods

open GoLean.Reflect

private def result (r : Except String α) (success : α → String) : String :=
  match r with
  | .error msg => "!" ++ msg
  | .ok x => success x

private def showBound (v : MethodValue) (name : String) : String :=
  if name == "-" then "-" else
    let nilReceiver := (v.shape == 3 && v.variant < 2) || (v.shape == 4 && v.variant == 1)
    let available := v.route != 2
    let outcome := if !available || (nilReceiver && name != "Beta") then "skip"
      else if name == "Alpha" then toString (v.stored+10)
      else if name == "Beta" then if nilReceiver then "-9" else toString (v.stored+20+3)
      else s!"z{v.stored}"
    s!"{name}:{available}:{outcome}"

def main : IO Unit := runTuple fun row => do
  let [shape, variant, route, idx, name, stored] := row
    | throw (IO.userError "expected Value methods profile")
  let v : MethodValue := ⟨shape.toNat,variant.toNat,route.toNat,stored⟩
  let target := ["Alpha","Beta","Zeta","hidden","Absent",""][name.toNat]?.getD ""
  return s!"{result (valueMethod v idx) (showBound v)}|{result (valueMethodByName v target) (showBound v)}|{result (valueNumMethod v) toString}|{result (valueInterface v) id}|{result (valueElem v) id}"
