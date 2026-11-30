namespace GoLean.Html.Template

inductive LookupError where
  | nilNamespace
  | emptyNamespace

-- Namespace entries are in Go's iteration order for this invocation.
-- https://github.com/golang/go/blob/go1.27.0/src/html/template/escape.go#L963-L971
def arbitraryTemplate (entries : Option (List α)) : Except LookupError α :=
  match entries with
  | none => .error .nilNamespace
  | some [] => .error .emptyNamespace
  | some (entry :: _) => .ok entry

-- The selected template supplies a lookup in its associated text namespace.
-- https://github.com/golang/go/blob/go1.27.0/src/html/template/escape.go#L952-L960
def escaperTemplate (entries : Option (List α)) (lookup : α → Option β)
    (derived : Option β) : Except LookupError (Option β) := do
  let entry ← arbitraryTemplate entries
  return (lookup entry).orElse (fun _ => derived)

theorem arbitraryTemplate_member (entries : List α) (t : α)
    (h : arbitraryTemplate (some entries) = .ok t) : t ∈ entries := by
  cases entries with
  | nil => simp [arbitraryTemplate] at h
  | cons first rest =>
    have ht : first = t := by simpa [arbitraryTemplate] using h
    subst t
    simp

theorem escaperTemplate_priority (first : α) (rest : List α)
    (lookup : α → Option β) (derived : Option β) (t : β) (h : lookup first = some t) :
    escaperTemplate (some (first :: rest)) lookup derived = .ok (some t) := by
  change Except.ok ((lookup first).orElse (fun _ => derived)) = _
  rw [h]
  rfl

theorem escaperTemplate_fallback (first : α) (rest : List α)
    (lookup : α → Option β) (derived : Option β) (h : lookup first = none) :
    escaperTemplate (some (first :: rest)) lookup derived = .ok derived := by
  change Except.ok ((lookup first).orElse (fun _ => derived)) = _
  rw [h]
  rfl

end GoLean.Html.Template
