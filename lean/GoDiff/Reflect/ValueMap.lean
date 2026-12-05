import GoDiff.Math.Bits.Tuple
import GoLean.Reflect.ValueMap

open GoLean.Reflect

private def result (r : Except String α) (render : α → String) : String :=
  match r with
  | .error msg => "!" ++ msg
  | .ok x => render x

private def entries (es : List MapEntry) : String :=
  String.intercalate "." ((es.mergeSort (fun a b => a.1 ≤ b.1)).map (fun (k,v) => s!"{k}:{v}"))

def main : IO Unit := runTuple fun row => do
  let [kind,state,hidden,key,keyMode,elemMode,pos,dest] := row
    | throw (IO.userError "expected Value map profile")
  let es : List MapEntry := if kind != 21 then [] else if state == 2 then [(0,10),(1,11),(2,12)]
    else if state == 3 then [(0,10)] else []
  let m : MapProfile := ⟨kind.toNat,state == 0,hidden == 1,es⟩
  let index := result (valueMapIndex m key.toNat keyMode.toNat) fun
    | none => "-"
    | some (n,ro) => s!"{n}:{ro}"
  let keys := result (valueMapKeys m) (fun keys => String.intercalate "." (keys.map toString))
  let range := result (valueMapRange m) (fun i => entries (i.attached.getD []))
  let set := valueSetMapIndex m key.toNat keyMode.toNat elemMode.toNat
  let setText := result set (fun _ => "ok") ++ ":" ++ entries (set.toOption.getD es)
  let pair :=
    if kind != 21 then "-|-"
    else
      let position : MapIter.Position := if pos == 0 then .fresh else if pos == 1 then
        match es with
        | [] => .exhausted
        | head :: tail => .current head tail
        else .exhausted
      let iterator : MapIter.Iterator := ⟨some es,position⟩
      s!"{result (valueSetIterKey iterator m.readOnly dest.toNat) (fun _ => "ok")}|{result (valueSetIterValue iterator m.readOnly dest.toNat) (fun _ => "ok")}"
  return s!"{index}|{keys}|{range}|{setText}|{pair}"
