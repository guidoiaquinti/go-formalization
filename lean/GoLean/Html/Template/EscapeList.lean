namespace GoLean.Html.Template

/-- Go 1.27.0 html/template/escape.go:585–596. The node dispatcher explicitly
threads its context and effects through each visited node. -/
def escapeList (escape : α → β → α) (dead : α → Bool)
    (context : α) (nodes : List β) : α :=
  match nodes with
  | [] => context
  | node :: rest =>
    let next := escape context node
    if dead next then next else escapeList escape dead next rest

theorem escapeList_empty (escape : α → β → α) (dead : α → Bool) (context : α) :
    escapeList escape dead context [] = context := rfl

theorem escapeList_stops (escape : α → β → α) (dead : α → Bool)
    (context : α) (node : β) (rest : List β)
    (terminal : dead (escape context node) = true) :
    escapeList escape dead context (node :: rest) = escape context node := by
  simp [escapeList, terminal]

theorem escapeList_continues (escape : α → β → α) (dead : α → Bool)
    (context : α) (node : β) (rest : List β)
    (live : dead (escape context node) = false) :
    escapeList escape dead context (node :: rest) =
      escapeList escape dead (escape context node) rest := by
  simp [escapeList, live]

end GoLean.Html.Template
