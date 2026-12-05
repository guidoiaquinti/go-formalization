import GoDiff.Math.Bits.Tuple
import GoLean.Container.List.Movement

open GoLean.Container.LinkedList

private def initialNode (values : Array Int) (id : Nat) : InsertionNode :=
  if id == 1 then ⟨values.size + 1, if values.isEmpty then 1 else 2, 0, 0⟩
  else if 2 ≤ id && id ≤ values.size + 1 then
    ⟨id - 1, if id == values.size + 1 then 1 else id + 1, 1, values[id - 2]!⟩
  else if id == values.size + 2 then ⟨0, 0, 0, -17⟩
  else if id == values.size + 3 then ⟨0, 0, 2, -19⟩
  else {}

private def render (count : Nat) (result : Option (Int × InsertionHeader)) : String :=
  match result with
  | none => "panic"
  | some (value, h) =>
    let nodes := List.range count |>.map fun i =>
      let n := h.node (i + 1)
      s!"{n.prev},{n.next},{n.owner},{n.value}"
    s!"{value} {h.length} " ++ String.intercalate " " nodes

def main : IO Unit := runTuple fun row => do
  let mode :: element :: anchor :: entries := row |
    throw (IO.userError "expected operation, element, anchor, and payloads")
  let h := InsertionHeader.mk entries.length (initialNode entries.toArray)
  let e := element.toNat
  let mark := anchor.toNat
  let result := match mode with
    | 0 => some (0, moveNode h e mark)
    | 1 => (moveToFront h e).map (0, ·)
    | 2 => (moveToBack h e).map (0, ·)
    | 3 => (moveBefore h e mark).map (0, ·)
    | 4 => (moveAfter h e mark).map (0, ·)
    | 5 => some (0, removeNode h e)
    | _ => remove h e
  return render (entries.length + 3) result
