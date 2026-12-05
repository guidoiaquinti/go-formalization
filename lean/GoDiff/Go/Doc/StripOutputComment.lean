import GoDiff.Math.Bits.Tuple
import GoLean.Go.Doc.StripOutputComment

open GoLean.Go.Doc

private def comments : Nat → List Int → IO (List StripOutputGroup)
  | 0, [] => pure []
  | n + 1, id :: start :: stop :: valid :: count :: rest => do
    if count < 0 || count.toNat > rest.length then throw (IO.userError "incomplete comment text")
    let text := if valid == 0 then .error () else .ok ((rest.take count.toNat).map Int.toNat)
    return ⟨id.toNat, ⟨⟨start, stop⟩, text⟩⟩ :: (← comments n (rest.drop count.toNat))
  | _, _ => throw (IO.userError "invalid stripOutputComment fixture")

def main : IO Unit := runTuple fun row => do
  let present :: left :: right :: stop :: statements :: nonnil :: capacity :: count :: tail := row |
    throw (IO.userError "incomplete stripOutputComment fixture")
  let inputs ← comments count.toNat tail
  let body := if present == 0 then none else
    some ⟨⟨left, right, statements.toNat⟩, ⟨left, stop⟩⟩
  let comments := if nonnil == 0 then none else some ⟨inputs, capacity.toNat⟩
  match stripOutputComment body comments with
  | .error () => return "panic"
  | .ok result =>
    let body := match result.body with
      | none => "nil"
      | some b => s!"{b.leftBrace},{b.rightBrace},{b.statementSlice}"
    let comments := match result.comments with
      | none => "nil"
      | some c => s!"{c.capacity}," ++
        String.intercalate "," (c.groups.map (toString ∘ StripOutputGroup.identity))
    return s!"{if result.copied then "copy" else "keep"}:{body}:{comments}"
