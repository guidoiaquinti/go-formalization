import GoLean.Html.Template.EscaperEdits

namespace GoLean.Html.Template

/-- Go 1.27.0 html/template/escape.go:628–635. The result of escapeTree is an
input. The edit map is projected onto the slot for the call node. -/
def escapeTemplate (original resolved : String) (output : α)
    (slot : Option (Option String)) : Except EditError (α × Option (Option String)) :=
  if resolved == original then .ok (output, slot)
  else do
    let edit ← editTemplateNode slot resolved
    pure (output, some (some edit))

theorem escapeTemplate_same (original : String) (output : α)
    (slot : Option (Option String)) :
    escapeTemplate original original output slot = .ok (output, slot) := by
  simp [escapeTemplate]

theorem escapeTemplate_newEdit (original resolved : String) (output : α)
    (different : resolved ≠ original) :
    escapeTemplate original resolved output (some none) =
      .ok (output, some (some resolved)) := by
  simp [escapeTemplate, different] <;> rfl

theorem escapeTemplate_shared (original resolved old : String) (output : α)
    (different : resolved ≠ original) :
    escapeTemplate original resolved output (some (some old)) = .error .shared := by
  simp [escapeTemplate, different] <;> rfl

theorem escapeTemplate_nilMap (original resolved : String) (output : α)
    (different : resolved ≠ original) :
    escapeTemplate original resolved output none = .error .nilMap := by
  simp [escapeTemplate, different] <;> rfl

end GoLean.Html.Template
