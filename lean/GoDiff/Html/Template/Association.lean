import GoLean.Html.Template.Association
import GoDiff.Math.Bits.Tuple

open GoLean.Html.Template.Association

private def describe (s : State) (id : Nat) : String :=
  if id == 0 then "nil"
  else
    let t := instanceAt s id
    let members := String.intercalate "," ((templates s id).map toString)
    s!"{id},{t.name},{t.left},{t.right};{members}"

private def run (s : State) : List Nat → List String
  | op :: owner :: a :: b :: rest =>
    let (next, output) :=
      match op with
      | 0 => let (next, id) := new s a; (next, describe next id)
      | 1 => let (next, id) := templateNew s owner a; (next, describe next id)
      | 2 => let (next, id) := newAssociated s owner a; (next, describe next id)
      | 3 => let (next, id) := delims s owner a b; (next, describe next id)
      | 4 => (s, describe s (lookup s owner a))
      | 5 => (s, describe s owner)
      | 6 => (s, (checkCanParse s owner).getD "")
      | 7 => (markEscaped s owner, "")
      | _ => (s, match must owner a with | .ok id => describe s id | .error e => s!"panic{e}")
    output :: run next rest
  | _ => []

def main : IO Unit := runTuple fun row => pure (String.intercalate "|" (run {} (row.map Int.toNat)))
