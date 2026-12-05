import GoLean.Go.Doc.BaseTypeName

namespace GoLean.Go.Doc

structure RemovableField where
  identity : Nat
  hasNames : Bool
  /-- A missing shape represents a typed-nil pointer that baseTypeName dereferences. -/
  type : Option BaseTypeExpr

structure RemovableFieldList where
  backing : Option (List (Option RemovableField))
  length : Nat

structure RemoveInterface where
  methods : Option RemovableFieldList
  incomplete : Bool

private def fieldDecision (name : String) : Option RemovableField → Option Bool
  | none => none
  | some field =>
    if field.hasNames then some true
    else field.type.map (fun expr => (baseTypeName expr).1 != name)

private def compactFields (name : String) (kept : List (Option RemovableField)) :
    List (Option RemovableField) → Bool × List (Option RemovableField)
  | [] => (false, kept)
  | field :: rest =>
    match fieldDecision name field with
    | none => (true, kept)
    | some true => compactFields name (kept ++ [field]) rest
    | some false => compactFields name kept rest

private def finishRemoval (input : RemoveInterface) (fields : RemovableFieldList)
    (failed : Bool) (kept : List (Option RemovableField)) : Bool × Option RemoveInterface :=
  let backing := fields.backing.map fun cells => kept ++ cells.drop kept.length
  let length := if failed then fields.length else kept.length
  let incomplete := input.incomplete || (!failed && kept.length < fields.length)
  (failed, some ⟨some ⟨backing, length⟩, incomplete⟩)

/-- Go 1.27.0, src/go/doc/exports.go:81–101. Each range read occurs at
    or after the write cursor, so the writes are a prefix overlay of the
    original backing cells. Preserve the old slice header on panic. -/
def removeAnonymousField (name : String) (input : Option RemoveInterface) :
    Bool × Option RemoveInterface :=
  match input with
  | none => (true, none)
  | some input =>
    match input.methods with
    | none => (true, some input)
    | some fields =>
      let (failed, kept) := compactFields name [] ((fields.backing.getD []).take fields.length)
      finishRemoval input fields failed kept

private theorem compactFields_spec (name : String) (kept fields : List (Option RemovableField)) :
    let safe := fields.takeWhile (fun field => (fieldDecision name field).isSome)
    compactFields name kept fields =
      (safe.length != fields.length, kept ++ safe.filter (fun field => fieldDecision name field == some true)) := by
  induction fields generalizing kept with
  | nil => simp [compactFields]
  | cons field rest ih =>
    cases status : fieldDecision name field with
    | none => simp [compactFields, status]
    | some keep => cases keep <;> simp [compactFields, status, ih, List.append_assoc]

/-- Every retained field appears in encounter order in the prefix of the
    original backing storage. On panic only the safe prefix has run,
    with the original length and Incomplete flag retained. -/
theorem removeAnonymousField_spec (name : String) (fields : RemovableFieldList) (incomplete : Bool) :
    let visible := (fields.backing.getD []).take fields.length
    let safe := visible.takeWhile (fun field => (fieldDecision name field).isSome)
    let kept := safe.filter (fun field => fieldDecision name field == some true)
    let failed := safe.length != visible.length
    removeAnonymousField name (some ⟨some fields, incomplete⟩) =
      let backing := fields.backing.map (fun cells => kept ++ cells.drop kept.length)
      (failed, some ⟨some ⟨backing, if failed then fields.length else kept.length⟩,
        incomplete || (!failed && kept.length < fields.length)⟩) := by
  simp only [removeAnonymousField, compactFields_spec, List.nil_append, finishRemoval]

theorem removeAnonymousField_nil (name : String) (incomplete : Bool) :
    removeAnonymousField name none = (true, none) ∧
    removeAnonymousField name (some ⟨none, incomplete⟩) =
      (true, some ⟨none, incomplete⟩) := ⟨rfl, rfl⟩

end GoLean.Go.Doc
