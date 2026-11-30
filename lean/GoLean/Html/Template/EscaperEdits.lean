namespace GoLean.Html.Template

inductive EditError where
  | shared
  | nilMap
  deriving Repr, BEq

-- The map is projected onto the targeted pointer key. None represents an
-- unallocated map or, inside an allocated map, an absent key.
private def recordEdit (slot : Option (Option α)) (edit : α) : Except EditError α :=
  match slot with
  | some (some _) => .error .shared
  | some none => .ok edit
  | none => .error .nilMap

-- https://github.com/golang/go/blob/go1.27.0/src/html/template/escape.go#L898-L919
def editActionNode (slot : Option (Option α)) (edit : α) := recordEdit slot edit
def editTemplateNode (slot : Option (Option α)) (edit : α) := recordEdit slot edit
def editTextNode (slot : Option (Option α)) (edit : α) := recordEdit slot edit

theorem editActionNode_duplicate (old edit : α) :
    editActionNode (some (some old)) edit = .error .shared := rfl

theorem editTemplateNode_duplicate (old edit : α) :
    editTemplateNode (some (some old)) edit = .error .shared := rfl

theorem editTextNode_duplicate (old edit : α) :
    editTextNode (some (some old)) edit = .error .shared := rfl

end GoLean.Html.Template
