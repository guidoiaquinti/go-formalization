import GoLean.Container.List.Operations

open GoLean.Container.LinkedList

def showResult {α : Type} (render : α → String) : Option α → String
  | none => "panic"
  | some value => render value

def outputRow (row : List String) : String :=
  match row with
  | ["len-nil"] => showResult toString (listLen none)
  | ["len", value] => showResult toString (listLen (some (value.toInt!)))
  | ["next-nil"] => showResult toString (elementNext none)
  | ["next", pointer, owner] =>
    let sentinel := if owner == "0" then none else some owner.toNat!
    showResult toString (elementNext (some ⟨pointer.toNat!, sentinel⟩))
  | ["back-nil"] => showResult (fun _ => "invalid") (pushBack 0 none)
  | "back" :: initial :: payload :: entries =>
    let state := if initial == "0" then BackState.zero
      else .initialized (entries.map String.toInt!)
    showResult (fun (result, value) =>
      String.intercalate "," (List.map toString (value :: result)))
      (pushBack payload.toInt! (some state))
  | _ => "invalid"

def main : IO Unit := do
  let input ← IO.getStdin
  let output ← IO.getStdout
  repeat
    let row ← input.getLine
    if row.isEmpty then break
    output.putStrLn (outputRow (row.trimAscii.toString.splitOn " "))
