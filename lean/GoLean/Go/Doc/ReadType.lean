import GoLean.Go.Doc.AnonymousField

namespace GoLean.Go.Doc

abbrev ReadTypeDoc := Option (Except Unit (List Nat))

inductive ReadTypeField where
  | invalid
  | named
  | anonymous (expr : BaseTypeExpr) (identity : Nat)

inductive ReadTypeShape where
  | invalid
  | other
  | struct (members : List ReadTypeField)
  | interface (members : List ReadTypeField)

structure ReadTypeSpec where
  name : Option LookupTypeName
  doc : ReadTypeDoc
  shape : ReadTypeShape

structure ReadTypeState where
  receiver : Option (Option ReaderTypeMap)
  edgesPresent : Bool
  oldDoc : List Nat
  oldStruct : Bool

structure ReadTypeResult where
  panicked : Bool := false
  insertedParent : Bool := false
  associated : Option Bool := none
  clearedSpec : Bool := false
  clearedDecl : Bool := false
  doc : List Nat
  isStruct : Bool
  inserted : List Nat := []
  marked : List Nat := []
  edges : List (Nat × Bool) := []

private def writeTypeEdge (key : Nat) (pointer : Bool) (edges : List (Nat × Bool)) :
    List (Nat × Bool) :=
  (key, pointer) :: edges.filter (fun entry => entry.1 != key)

private def readTypeFields (edgesPresent : Bool) :
    List ReadTypeField → ReaderTypeMap → ReadTypeResult → ReadTypeResult
  | [], _, out => out
  | .invalid :: _, _, out => {out with panicked := true}
  | .named :: rest, types, out => readTypeFields edgesPresent rest types out
  | .anonymous expr fresh :: rest, types, out =>
    let observed := recordAnonymousField (some (some types)) (some edgesPresent) expr fresh
    let types := match observed.inserted with
      | none => types
      | some (id, entry) => fun key => if key == entry.name then some (some id) else types key
    let out := {out with
      panicked := observed.panicked
      inserted := out.inserted ++ (observed.inserted.map Prod.fst).toList
      marked := out.marked ++ observed.marked.toList
      edges := observed.edge.elim out.edges (fun (id, pointer) => writeTypeEdge id pointer out.edges)}
    if out.panicked then out else readTypeFields edgesPresent rest types out

private def finishReadType (state : ReadTypeState) (spec : ReadTypeSpec) (decl : Option ReadTypeDoc)
    (preserve : Bool) (types : ReaderTypeMap) (out : ReadTypeResult) : ReadTypeResult := Id.run do
  let out := {out with associated := some decl.isSome}
  let doc ← match spec.doc with
    | some doc => pure doc
    | none =>
      match decl with
      | some doc => pure (doc.getD (.ok []))
      | none => return {out with panicked := true}
  let out := {out with clearedSpec := !preserve, clearedDecl := !preserve && decl.isSome}
  if !preserve && decl.isNone then return {out with panicked := true}
  let .ok doc := doc | return {out with panicked := true}
  let out := {out with doc := doc}
  match spec.shape with
  | .invalid => return {out with panicked := true}
  | .other => return {out with isStruct := false}
  | .struct members => return readTypeFields state.edgesPresent members types {out with isStruct := true}
  | .interface members => return readTypeFields state.edgesPresent members types {out with isStruct := false}

/-- Go 1.27.0, src/go/doc/reader.go:363–395. The result records partial updates
even on panic, with pending AST clearing and embedding in source order. -/
def readType (state : ReadTypeState) (spec : Option ReadTypeSpec) (decl : Option ReadTypeDoc)
    (preserve : Bool) (fresh : Nat) : ReadTypeResult := Id.run do
  let out : ReadTypeResult := {doc := state.oldDoc, isStruct := state.oldStruct}
  let some spec := spec | return {out with panicked := true}
  let some name := spec.name | return {out with panicked := true}
  match lookupType name state.receiver with
  | .error () => return {out with panicked := true}
  | .ok .nil => return out
  | .ok result =>
    let types := ((state.receiver.getD none).getD fun _ => none)
    match result with
    | .existing _ => return finishReadType state spec decl preserve types out
    | .inserted _ =>
      return finishReadType {state with edgesPresent := true} spec decl preserve
        (fun key => if key == name then some (some fresh) else types key)
        {out with insertedParent := true}
    | .nil => return out

theorem readType_skip (state : ReadTypeState) (spec : ReadTypeSpec) (decl : Option ReadTypeDoc)
    (preserve : Bool) (fresh : Nat) (name : LookupTypeName) (named : spec.name = some name)
    (absent : lookupType name state.receiver = .ok .nil) :
    readType state (some spec) decl preserve fresh = {doc := state.oldDoc, isStruct := state.oldStruct} := by
  simp [readType, named, absent]

theorem readType_specDoc (state : ReadTypeState) (spec : ReadTypeSpec)
    (declDoc : ReadTypeDoc) (name text : List Nat) (fresh id : Nat) (preserve : Bool)
    (named : spec.name = some name) (found : lookupType name state.receiver = .ok (.existing id))
    (specDoc : spec.doc = some (.ok text)) (shape : spec.shape = .other) :
    readType state (some spec) (some declDoc) preserve fresh =
      {associated := some true, clearedSpec := !preserve, clearedDecl := !preserve,
       doc := text, isStruct := false} := by
  cases preserve <;> simp [readType, finishReadType, named, found, specDoc, shape] <;> rfl

theorem readType_docFailure (state : ReadTypeState) (spec : ReadTypeSpec)
    (declDoc : ReadTypeDoc) (name : List Nat) (fresh id : Nat) (preserve : Bool)
    (named : spec.name = some name) (found : lookupType name state.receiver = .ok (.existing id))
    (specDoc : spec.doc = some (.error ())) :
    readType state (some spec) (some declDoc) preserve fresh =
      {panicked := true, associated := some true, clearedSpec := !preserve, clearedDecl := !preserve,
       doc := state.oldDoc, isStruct := state.oldStruct} := by
  cases preserve <;> simp [readType, finishReadType, named, found, specDoc] <;> rfl

end GoLean.Go.Doc
