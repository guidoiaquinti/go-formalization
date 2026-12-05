import GoLean.Go.Doc.MatchFields

namespace GoLean.Go.Doc

inductive MatchDeclType where
  | structureType (fields : Option MatchFieldList)
  | interfaceType (methods : Option MatchFieldList)
  | other

inductive MatchDeclSpec where
  | value (names : Option (List (Option MatchFieldName)))
  | typeSpec (node : Option (Option MatchFieldName × MatchDeclType))
  | other

private def fieldGroups (node : Option MatchFieldList) :
    List (Option (List (Option MatchFieldName))) :=
  node.elim [none] (fun fields => fields.getD [])

private def specGroups : MatchDeclSpec → List (Option (List (Option MatchFieldName)))
  | .value names => [names]
  | .typeSpec none => [none]
  | .typeSpec (some (name, type)) =>
    some [name] :: (match type with
      | .structureType fields => fieldGroups fields
      | .interfaceType methods => fieldGroups methods
      | .other => [])
  | .other => []

/-- Go 1.27.0, src/go/doc/filter.go:24–52. A declaration visits value
    names, or a type name followed by its fields or methods, in source
    order. The projection lists potential visits and includes markers for
    nil pointer dereferences. The shared field scan stops before looking at
    any entries after a match or panic. -/
def matchDecl (declaration : Option (List MatchDeclSpec)) (callback : Bool) :
    Except Unit Bool × List (List Nat) :=
  match declaration with
  | none => (.error (), [])
  | some specs => matchFields (some (specs.flatMap specGroups)) callback

private def potentialNames : MatchDeclSpec → List (Option MatchFieldName)
  | .value names => names.getD [none]
  | .typeSpec none => [none]
  | .typeSpec (some (name, type)) =>
    name :: (match type with
      | .structureType fields | .interfaceType fields =>
        fields.elim [none] (fun fields =>
          (fields.getD []).flatMap (fun field => field.getD [none]))
      | .other => [])
  | .other => []

private theorem specGroups_names (spec : MatchDeclSpec) :
    (specGroups spec).flatMap (fun group => group.getD [none]) = potentialNames spec := by
  cases spec with
  | value names => simp [specGroups, potentialNames]
  | other => rfl
  | typeSpec node =>
    rcases node with _ | ⟨name, typ⟩
    · rfl
    · cases typ with
      | other => rfl
      | structureType fields | interfaceType fields =>
        cases fields <;> rfl

private theorem names_in_order (specs : List MatchDeclSpec) :
    (specs.flatMap specGroups).flatMap (fun group => group.getD [none]) =
      specs.flatMap potentialNames := by
  induction specs with
  | nil => rfl
  | cons spec rest ih => simp [List.flatMap_cons, List.flatMap_append, specGroups_names, ih]

/-- Every declaration reduces to a prefix of calls that reject and at
    most one accepting or panicking name. A nil declaration, nil callback
    or a reached malformed AST pointer produces the modeled panic. -/
theorem matchDecl_spec (specs : List MatchDeclSpec) (callback : Bool) :
    let names := specs.flatMap potentialNames
    let rejections := names.takeWhile (fun name =>
      callback && (name.bind MatchFieldName.reply == some false))
    let stop := (names.drop rejections.length).head?
    matchDecl (some specs) callback =
      (match stop with
       | none => .ok false
       | some cell =>
         if callback then ((cell.bind MatchFieldName.reply).elim (.error ()) .ok) else .error (),
       (rejections ++ stop.toList).filterMap (fun cell =>
         if callback then cell.map MatchFieldName.bytes else none)) := by
  unfold matchDecl
  have reuse := matchFields_spec (some (specs.flatMap specGroups)) callback
  dsimp only [Option.getD_some] at reuse
  rw [names_in_order] at reuse
  exact reuse

theorem matchDecl_nil (callback : Bool) : matchDecl none callback = (.error (), []) := rfl

end GoLean.Go.Doc
