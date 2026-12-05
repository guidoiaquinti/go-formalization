namespace GoLean.Go.Types.CheckerFieldUniqueness

inductive Name where
  | blank
  | exported (spelling : Nat)
  | local (spelling packagePath : Nat)
  deriving DecidableEq, Repr

structure Member where
  name : Name
  position : Option Nat
  deriving DecidableEq, Repr

inductive Diagnostic where
  | method (position : Option Nat)
  | field (position : Nat)
  deriving DecidableEq, Repr

private def fieldConflicts (methods : List Member) (field : Member) : List Diagnostic :=
  if field.name = .blank then []
  else
    match methods.find? (fun m => m.name == field.name) with
    | none => []
    | some m => .method m.position :: field.position.toList.map .field

/-- Go 1.27.0, go/types/decl.go:732–760, errors.go:addAltDecl, and
object.go:Id. The method table and the nonblank field names are each unique.
Exported names ignore package identity. A field without a source position
does not contribute a secondary diagnostic. -/
def checkerCheckFieldUniqueness (isStruct : Bool) (methods fields : List Member) :
    List Diagnostic :=
  if isStruct then fields.flatMap (fieldConflicts methods) else []

theorem checkerCheckFieldUniqueness_exported (tag methodPos fieldPos : Nat)
    (tail : List Member) :
    checkerCheckFieldUniqueness true (⟨.exported tag, some methodPos⟩ :: tail)
      [⟨.exported tag, some fieldPos⟩] = [.method (some methodPos), .field fieldPos] := by
  simp [checkerCheckFieldUniqueness, fieldConflicts]

theorem checkerCheckFieldUniqueness_local (tag one two methodPos fieldPos : Nat) :
    checkerCheckFieldUniqueness true [⟨.local tag one, some methodPos⟩]
      [⟨.local tag two, some fieldPos⟩] =
      if one = two then [.method (some methodPos), .field fieldPos] else [] := by
  by_cases same : one = two
  · subst two
    simp [checkerCheckFieldUniqueness, fieldConflicts]
  · simp [checkerCheckFieldUniqueness, fieldConflicts, same]

theorem checkerCheckFieldUniqueness_no_alternate (tag methodPos : Nat) :
    checkerCheckFieldUniqueness true [⟨.exported tag, some methodPos⟩]
      [⟨.exported tag, none⟩] = [.method (some methodPos)] := by
  simp [checkerCheckFieldUniqueness, fieldConflicts]

theorem checkerCheckFieldUniqueness_ignores_blank (methods fields : List Member)
    (pos : Option Nat) :
    checkerCheckFieldUniqueness true methods (⟨.blank, pos⟩ :: fields) =
      checkerCheckFieldUniqueness true methods fields := by
  simp [checkerCheckFieldUniqueness, fieldConflicts]

theorem checkerCheckFieldUniqueness_field_order (methods first second : List Member) :
    checkerCheckFieldUniqueness true methods (first ++ second) =
      checkerCheckFieldUniqueness true methods first ++ checkerCheckFieldUniqueness true methods second := by
  simp [checkerCheckFieldUniqueness]

theorem checkerCheckFieldUniqueness_nonstruct (methods fields : List Member) :
    checkerCheckFieldUniqueness false methods fields = [] := rfl

end GoLean.Go.Types.CheckerFieldUniqueness
