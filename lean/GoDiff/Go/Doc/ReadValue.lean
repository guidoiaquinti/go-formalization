import GoDiff.Math.Bits.Tuple
import GoLean.Go.Doc.ReadValue

open GoLean.Go.Doc

private def bytes (s : String) : List Nat := s.toUTF8.data.toList.map UInt8.toNat

private def spec (r : List Int) : IO ReadValueSpec := do
  let tag :: values :: names := r | throw (IO.userError "incomplete ValueSpec")
  if tag == -1 then return .invalid
  if tag == -2 then return .nilValue
  let typ : Option BaseTypeExpr :=
    match tag with
    | 0 => none
    | 1 => some (.ident "Type")
    | 2 => some (.ident "Other")
    | 3 => some (.ident "local")
    | 4 => some (.selector (.ident "pkg") "Type")
    | 5 => some (.star (.index (.ident "Type")))
    | 6 => some (.ident "_")
    | 7 => some (.ident (String.ofList [Char.ofNat 206, Char.ofNat 169]))
    | _ => some .other
  return .value typ (values == 1) (names.map fun n =>
    if n < 0 then none else some (bytes ("N" ++ toString n)))

private def wire (data : List Nat) : String := String.intercalate "," (data.map toString)

def main : IO Unit := runTuple fun row => do
  let width :: readerMode :: mode :: kind :: docMode :: order :: rest := row |
    throw (IO.userError "missing reader values profile")
  let specs ← ((rest.splitOn (-9)).drop 1).mapM spec
  let types : ReaderTypeMap := fun key =>
    if key != bytes "Type" then none
    else if readerMode == 3 then some none
    else if readerMode == 4 then some (some 1)
    else none
  let w := width.toNat
  let reader : Option (ReadValueReader w) :=
    if readerMode == 0 then none else
    some ⟨mode, if readerMode == 1 then none else some types, 2, BitVec.ofInt w order⟩
  let doc := if docMode == 0 then .ok [] else
    if docMode == 1 then .ok (bytes "value docs\n") else .error ()
  let decl := if kind < 0 then none else some (kind == 1, specs, doc)
  let result := readValue reader decl
  let rendered := result.entry.map fun entry =>
    let dst := match entry.destination with
      | .package => "0"
      | .named id => toString id
    String.intercalate ":" [dst, toString entry.order.toInt,
      wire entry.doc, String.intercalate "|" (entry.names.map wire)]
  return String.intercalate ":" [
    if result.panicked then "panic" else "ok",
    (result.inserted.map (wire ∘ NewNamedType.name ∘ Prod.snd)).getD "-",
    if result.clearDoc then "1" else "0",
    (result.order.map (toString ∘ BitVec.toInt)).getD "-",
    rendered.getD "-"]
