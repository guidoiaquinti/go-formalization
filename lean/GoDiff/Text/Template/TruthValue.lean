import GoLean.Text.Template.TruthValue

open GoLean.Text.Template

private def decode (tag : String) (value : Nat) : IO TruthValue :=
  match tag with
  | "invalid" => pure .invalid
  | "length" => pure (.length value)
  | "bool" => pure (.boolean (value != 0))
  | "number" => pure (.number (value != 0))
  | "nilable" => pure (.nilable (value != 0))
  | "interface" => pure (.nilable (value == 1))
  | "struct" => pure .structureValue
  | _ => throw (IO.userError s!"invalid truth tag: {tag}")

def main : IO Unit := do
  let stdin ← IO.getStdin
  let stdout ← IO.getStdout
  repeat
    let line ← stdin.getLine
    if line.isEmpty then break
    let [tag, data] := line.trimAscii.toString.splitOn " "
      | throw (IO.userError s!"invalid truth row: {line}")
    let some value := data.toNat?
      | throw (IO.userError s!"invalid truth input: {line}")
    let input ← decode tag value
    let (truth, ok) := reflectedTruth input
    let dynamicValue :=
      match tag, value with
      | "invalid", _ | "interface", 1 => none
      | "interface", 2 => some (.boolean false)
      | "interface", 3 => some (.nilable true)
      | _, _ => some input
    let (dynamic, dynamicOK) := dynamicTruth dynamicValue
    stdout.putStrLn s!"{truth} {ok} {dynamic} {dynamicOK}"
