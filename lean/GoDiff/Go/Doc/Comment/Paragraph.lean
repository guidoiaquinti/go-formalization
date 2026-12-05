import GoLean.Go.Doc.Comment.Paragraph

open GoLean.Go.Doc.Comment

private def parseBytes (text : String) : IO (List (BitVec 8)) :=
  (text.splitOn ",").tail.mapM fun field =>
    match field.toNat? with
    | some byte => pure (BitVec.ofNat 8 byte)
    | none => throw (IO.userError s!"not a byte: {field}")

private def wire (data : List (BitVec 8)) : String :=
  "x" ++ String.join (data.map fun b => "," ++ toString b.toNat)

private def bytes (data : String) : List (BitVec 8) :=
  data.toUTF8.data.toList.map UInt8.toBitVec

private def first : LinkRef := ⟨0, ⟨bytes "existing", bytes "https://existing.example", true⟩⟩
private def second : LinkRef := ⟨1, ⟨bytes "archived", bytes "https://archived.example", false⟩⟩
private def external : LinkRef := ⟨2, ⟨bytes "external", bytes "https://external.example", true⟩⟩

private def initialState (present doc index preset : Bool) : Option ParagraphState :=
  if !present then none else
    let definitions := if doc then some (if preset then [first, second] else []) else none
    let lookup :=
      if index then some (if preset then [(first.value.text, some first), (external.value.text, some external),
        (bytes "nil", none)] else []) else none
    some ⟨definitions, lookup, 3⟩

private def showDefinition (d : LinkDefinition) : String :=
  wire d.text ++ ":" ++ wire d.url ++ ":" ++ toString d.used

private def showRef (ref : LinkRef) : String :=
  toString ref.id ++ ":" ++ showDefinition ref.value

private def showState (state : Option ParagraphState) : String :=
  match state with
  | none => "no-receiver"
  | some d =>
    let definitions := d.definitions.map (fun refs => "doc" ++ String.join (refs.map fun ref => ";" ++ showRef ref)) |>.getD "no-doc"
    let map := d.lookup.map (fun entries =>
      let cooked := entries.map (fun (key, ref) => wire key ++ "=" ++ (ref.map showRef |>.getD "nil"))
      "map" ++ String.join ((cooked.mergeSort (· ≤ ·)).map fun line => ";" ++ line)) |>.getD "no-map"
    definitions ++ " " ++ map

def main : IO Unit := do
  let stdin ← IO.getStdin
  let stdout ← IO.getStdout
  repeat
    let row ← stdin.getLine
    if row.isEmpty then break
    let present :: doc :: index :: preset :: input := row.trimAscii.toString.splitOn " "
      | throw (IO.userError "invalid documentation paragraph row")
    let lines ← input.mapM parseBytes
    let (result, state) := paragraph (initialState (present == "1") (doc == "1") (index == "1") (preset == "1")) lines
    let outcome := match result with
      | .plain body => "plain:" ++ wire body
      | .linkDefinitions => "definitions"
      | .panic => "panic"
    let parsed := lines.map fun line => (parseLink line).map showDefinition |>.getD "none"
    stdout.putStrLn (String.intercalate " " (outcome :: showState state :: parsed))
