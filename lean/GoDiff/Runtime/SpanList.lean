import GoLean.Runtime.SpanList
import GoDiff.Math.Bits.Tuple

open GoLean.Runtime.SpanList

private def head (ids : List Nat) : Head :=
  ⟨ids.head?.getD 0, ids.getLast?.getD 0⟩

private def links (order : List Nat) (owner span : Nat) : Option Link := do
  let pos ← order.idxOf? span
  some ⟨order[pos+1]?.getD 0, if pos == 0 then 0 else order[pos-1]?.getD 0, owner⟩

private def makeState (left right : List Nat) (variant span : Nat) : Lists :=
  let heads := #[{}, head left, if variant == 3 then ⟨0,5⟩ else head right]
  let nodes := (List.range 6).toArray.map fun id =>
    if id == span && variant == 1 then ⟨5,0,0⟩
    else if id == span && variant == 2 then ⟨0,5,0⟩
    else ((links left 1 id).orElse fun _ => links right 2 id).getD {}
  ⟨heads, nodes⟩

private def snapshot (s : Lists) (observation : String := "-") : String :=
  let headers := [1,2].map fun id =>
    let row := getHead s id
    s!"{row.first}:{row.last}"
  let neighbors := [1,2,3,4,5].map fun id =>
    let row := getLink s id
    s!"{row.next}:{row.prev}:{row.owner}"
  String.intercalate " " (observation :: headers ++ neighbors)

private def change (result : Option Lists) (label : String) : String :=
  match result with
  | some s => snapshot s
  | none => s!"fatal error: mSpanList.{label}"

def main : IO Unit := runTuple fun row => do
  let op :: list :: span :: variant :: split :: ids := row
    | throw (IO.userError "invalid span-list fixture")
  let left := (ids.take split.toNat).map Int.toNat
  let right := (ids.drop split.toNat).map Int.toNat
  let s := makeState left right variant.toNat span.toNat
  let l := list.toNat
  let n := span.toNat
  match op with
  | 0 => return snapshot (initList s l)
  | 1 => return snapshot s (toString (isEmpty s l))
  | 2 => return snapshot s (toString (inList s n))
  | 3 => return change (insert s l n) "insert"
  | 4 => return change (insertBack s l n) "insertBack"
  | 5 => return change (remove s l n) "remove"
  | 6 => return snapshot (takeAll s l (3-l))
  | _ => throw (IO.userError "invalid span-list operation")
