import GoDiff.Math.Bits.Tuple
import GoLean.Reflect.ValueAssignment

open GoLean.Reflect

private def render (r : Except String α) (success : α → String) : String :=
  match r with
  | .error msg => "!" ++ msg
  | .ok x => success x

private def raw (xs : List Nat) : String := String.intercalate "." (xs.map toString)

def main : IO Unit := runTuple fun row => do
  let [shape,route,source,variant,seq,len,i,j] := row
    | throw (IO.userError "expected Value assignment profile")
  let kind := [0,1,2,24,23,23,23,23,26,20,22][shape.toNat]?.getD 0
  let dst : AssignValue := ⟨kind,route.toNat,[4,5,6].contains shape⟩
  let codes := if variant == 0 then [] else if variant == 1 then [0] else [0,195,169,255]
  let text := "str:" ++ raw codes
  let b := if variant == 0 then "slice:true:" else if variant == 1 then "slice:false:"
    else "slice:false:9.11"
  let p := if variant == 0 then "ptr:0" else "ptr:2"
  let compatible := source == 1 || source == 2 || shape == 9 ||
    (source == 5 && [4,5].contains shape) || (source == 6 && shape == 8)
  let data :=
    if source == 4 then text else if source == 5 then b else if source == 6 then p
    else if source == 7 then "int:42"
    else if source == 2 then
      ["-","false","named:0","str:","slice:true:","slice:true:","slice:true:","slice:true:","ptr:0","iface:nil","ptr:0"][shape.toNat]?.getD "-"
    else ["-","true","named:-17","str:120","slice:false:8","slice:false:8","slice:false:8","slice:false:8","ptr:2","int:42","ptr:2"][shape.toNat]?.getD "-"
  let swapKind := if seq == 0 then 0 else if seq == 1 then 17 else 23
  let seqData := if seq == 2 then [] else (List.range (len.toNat+2)).map (fun n => if seq == 10 then 0 else n+1)
  let swap := render (swapper swapKind len.toNat seqData i j) (fun (ok,xs) => s!"{ok}:{raw xs}")
  return s!"{render (valueSet dst source.toNat compatible data) id}|{render (valueSetBytes dst b) id}|{render (valueSetPointer dst p) id}|{render (valueSetString dst text) id}|{swap}"
