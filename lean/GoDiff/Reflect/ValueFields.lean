import GoDiff.Math.Bits.Tuple
import GoLean.Reflect.ValueFields

open GoLean.Reflect

private def leaf (start : Nat) : FieldShape :=
  .object 1 [("Shared",false,false,.number start),("Public",false,false,.number (start+1)),
    ("hidden",false,true,.number (start+2))]

private def left : FieldShape := .object 2 [("FieldLeaf",true,false,leaf 20)]
private def right (nil : Bool) : FieldShape := .object 3 [("FieldLeaf",true,false,.pointer nil (leaf 30))]
private def priv : FieldShape := .object 4 [("Promoted",false,false,.number 70),("hidden",false,true,.number 71)]

private def shape (profile : Int) (nil : Bool) : FieldShape :=
  match profile with
  | 0 => .invalid
  | 1 => .other
  | 2 => leaf 10
  | 3 => .object 5 [
    ("FieldLeaf",true,false,.pointer nil (leaf 40)),("fieldPrivate",true,true,priv),
    ("Shared",false,false,.number 60),("Nested",false,false,leaf 50),("hidden",false,true,.number 61)]
  | 4 => .object 6 [("FieldLeft",true,false,left),("FieldRight",true,false,right nil),("Local",false,false,.number 62)]
  | _ => .object 7 [("Exported",false,false,.number 63),("FieldLeft",true,false,left),("hidden",false,true,.number 64)]

private def render (r : Except String α) (success : α → String) : String :=
  match r with
  | .error msg => "!" ++ msg
  | .ok x => success x

private def value (v : FieldValue) : String :=
  let rep := match v.shape with
    | .invalid => "-"
    | .other => "bool"
    | .number n => s!"n{n}"
    | .object id _ => s!"s{id}"
    | .pointer nil _ => if nil then "p0" else "p1"
  if fieldKind v.shape == 0 then "-" else
    let ro := v.sticky || v.embedding
    s!"{rep}:{v.addressable}:{v.addressable && !ro}:{!ro}"

private def name (n : Int) : String :=
  ["Shared","Public","hidden","Promoted","FieldLeaf","Nested","Local","Absent","FieldLeft","Exported","fieldPrivate"][n.toNat]?.getD ""

private def predicate (mode : Int) (target field : String) : Bool :=
  if mode == 1 then field == "Shared" || field == "Public"
  else if mode == 2 then field == "Local" || field == "Promoted"
  else if mode == 3 then field.startsWith "Field"
  else field == target

def main : IO Unit := runTuple fun row => do
  let profile :: route :: nil :: idx :: n :: mode :: path := row
    | throw (IO.userError "expected Value field profile")
  let s := shape profile (nil == 1)
  let v : FieldValue := ⟨s,route != 0 && profile > 1,route == 2 && profile > 1,false⟩
  let target := name n
  let indexed := render (valueFieldByIndexErr v path) (fun v => (v.map value).getD "nil-error")
  return s!"{render (valueField v idx) value}|{render (valueFieldByIndex v path) value}|{indexed}|{render (valueFieldByName v target) value}|{render (valueFieldByNameFunc v (predicate mode target) (mode == 4)) value}|{render (valueNumField v) toString}"
