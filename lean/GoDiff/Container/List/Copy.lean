import GoDiff.Math.Bits.Tuple
import GoLean.Container.List.Copy

open GoLean.Container.LinkedList

private def initialNodes (values : List Int) (offset : Nat) : List (Nat × Int) :=
  (values.zipIdx offset).map Prod.swap

private def renderID : Sum Nat Nat → String
  | .inl id => s!"old{id}"
  | .inr id => s!"new{id}"

private def renderList (render : α → String) (state : CopyList α) : String :=
  (if state.initialized then "initialized" else "zero")
    ++ String.join (state.nodes.map fun (id, value) => s!" {render id}:{value}")

def main : IO Unit := runTuple fun row => do
  let front :: destKind :: sourceKind :: n :: payload := row |
    throw (IO.userError "expected operation, receiver kind, source kind and payloads")
  let dest := if destKind == 0 then none
    else some (CopyList.mk (destKind == 2) (initialNodes (payload.take n.toNat) 0))
  let source := if sourceKind == 0 then .absent
    else if sourceKind == 3 then .self
    else .separate ⟨sourceKind == 2, initialNodes (payload.drop n.toNat) n.toNat⟩
  let result := if front == 0 then pushBackList dest source else pushFrontList dest source
  let destOut := result.destination.elim "nil" (renderList renderID)
  let sourceOut := match result.source with
    | .absent => "nil"
    | .self => "alias"
    | .separate state => renderList (fun id => s!"old{id}") state
  return (if result.panicked then "panic " else "ok ") ++ destOut ++ " / " ++ sourceOut
