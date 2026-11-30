namespace GoLean.Go.Types.SelectionFields

/-- Stored fields of a Go selection. Zero identity represents a nil interface.
    The optional list distinguishes a nil index slice from a nonnil empty one. -/
structure Selection where
  kind : Int
  receiver : Nat
  object : Nat
  index : Option (List Int)
  indirect : Bool

/-- Direct selection.go projections. None in the outer Option means nil receiver panic. -/
def kind (s : Option Selection) := s.map Selection.kind
def recv (s : Option Selection) := s.map Selection.receiver
def obj (s : Option Selection) := s.map Selection.object
def index (s : Option Selection) := s.map Selection.index
def indirect (s : Option Selection) := s.map Selection.indirect

theorem kind_stored (s : Selection) : kind (some s) = some s.kind := rfl
theorem recv_stored (s : Selection) : recv (some s) = some s.receiver := rfl
theorem obj_stored (s : Selection) : obj (some s) = some s.object := rfl
theorem index_stored (s : Selection) : index (some s) = some s.index := rfl
theorem indirect_stored (s : Selection) : indirect (some s) = some s.indirect := rfl

end GoLean.Go.Types.SelectionFields
