import GoDiff.Math.Bits.Tuple
import GoLean.Container.List.Insertion

open GoLean.Container.LinkedList

private def initialNode (values : Array Int) (initialized : Bool) (id : Nat) :
    InsertionNode :=
  if id == 1 then
    if initialized then ⟨values.size + 1, if values.isEmpty then 1 else 2, 0, 0⟩ else {}
  else if 2 ≤ id && id ≤ values.size + 1 then
    ⟨id - 1, if id == values.size + 1 then 1 else id + 1, 1, values[id - 2]!⟩
  else if id == values.size + 3 then ⟨0, 0, 2, 0⟩
  else if id == values.size + 2 then ⟨1, 1, 2, 0⟩
  else {}

private def render (result : Option InsertionResult) : String :=
  match result with
  | none => "panic"
  | some r =>
    let nodes := List.range r.header.length |>.map (· + 2)
    let pieces := (1 :: nodes).map fun id =>
      let n := r.header.node id
      s!"{n.prev},{n.next},{n.owner},{n.value}"
    s!"{r.returned} {r.header.length} " ++ String.intercalate " " pieces

def main : IO Unit := runTuple fun row => do
  let mode :: initialized :: index :: value :: entries := row |
    throw (IO.userError "expected operation, initialization, index, value, and entries")
  let header := InsertionHeader.mk entries.length (initialNode entries.toArray (initialized == 1))
  let fresh := entries.length + 2
  let anchor := index.toNat + 1
  let mark := if index == -1 then 0 else if index == -2 then fresh + 1
    else if index == -3 then fresh + 2 else anchor
  return render <| match mode with
  | 0 => some (insertNode { header with node := fun id =>
      if id == fresh then { header.node id with value := value } else header.node id } fresh anchor)
  | 1 => some (insertValue header fresh anchor value)
  | 2 => pushFront (if initialized < 0 then none else some header) fresh value
  | 3 => insertBefore header fresh mark value
  | _ => insertAfter header fresh mark value
