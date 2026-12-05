import GoDiff.Math.Bits.Tuple
import GoLean.Go.Doc.ExampleOutput

open GoLean.Go.Doc

private def comments : Nat → List Int → IO (List ExampleOutputComment)
  | 0, [] => pure []
  | n + 1, start :: stop :: valid :: count :: rest => do
    if count < 0 || count.toNat > rest.length then throw (IO.userError "incomplete comment text")
    let text := if valid == 0 then .error () else .ok ((rest.take count.toNat).map Int.toNat)
    return ⟨⟨start, stop⟩, text⟩ :: (← comments n (rest.drop count.toNat))
  | _, _ => throw (IO.userError "invalid exampleOutput comment fixture")

def main : IO Unit := runTuple fun row => do
  let present :: start :: stop :: count :: tail := row |
    throw (IO.userError "incomplete exampleOutput fixture")
  let inputs ← comments count.toNat tail
  match exampleOutput (if present == 0 then none else some ⟨start, stop⟩) inputs with
  | .error () => return "panic"
  | .ok result =>
    let output := String.intercalate "," (result.output.map toString)
    return s!"{if result.recognized then 1 else 0}:{if result.unordered then 1 else 0}:{output}"
