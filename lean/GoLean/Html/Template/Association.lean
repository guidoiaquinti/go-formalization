namespace GoLean.Html.Template.Association

structure Template where
  name : Nat := 0
  namespaceID : Nat := 0
  textID : Nat := 0
  left : Nat := 0
  right : Nat := 0
  deriving Inhabited

structure Namespace where
  entries : List (Nat × Nat) := []
  escaped : Bool := false
  deriving Inhabited

structure State where
  instances : Array Template := #[{}]
  spaces : Array Namespace := #[{}]
  hidden : List (Nat × Template) := []

def instanceAt (s : State) (id : Nat) : Template :=
  if id < 1000 then s.instances[id]!
  else ((s.hidden.find? (fun entry => entry.1 == id)).map Prod.snd).getD {}

private def replace (s : State) (id : Nat) (t : Template) : State :=
  if id < 1000 then { s with instances := s.instances.set! id t }
  else { s with hidden := (id, t) :: s.hidden.filter (fun entry => entry.1 != id) }

def new (s : State) (name : Nat) : State × Nat :=
  let id := s.instances.size
  let ns := s.spaces.size
  ({ s with instances := s.instances.push ⟨name, ns, id, 0, 0⟩, spaces := s.spaces.push ⟨[(name, id)], false⟩ }, id)

def lookup (s : State) (owner name : Nat) : Nat :=
  let space := s.spaces[(instanceAt s owner).namespaceID]!
  ((space.entries.find? (fun entry => entry.1 == name)).map Prod.snd).getD 0

def templates (s : State) (owner : Nat) : List Nat :=
  (s.spaces[(instanceAt s owner).namespaceID]!.entries.map Prod.snd).mergeSort

def newAssociated (s : State) (owner name : Nat) : State × Nat :=
  let src := instanceAt s owner
  let ns := src.namespaceID
  let id := s.instances.size
  let existing := lookup s owner name
  let s := if existing == 0 then s
    else
      let detached := s.spaces.size
      let hiddenID := 1000 + detached
      let node : Template := ⟨name, detached, hiddenID, 0, 0⟩
      let changed := replace s existing node
      { changed with hidden := (hiddenID, node) :: changed.hidden,
                     spaces := changed.spaces.push ⟨[(name, hiddenID)], false⟩ }
  let oldSpace := s.spaces[ns]!
  let space := { oldSpace with entries := (name, id) :: oldSpace.entries.filter (fun e => e.1 != name) }
  ({ s with instances := s.instances.push { src with name, textID := id }, spaces := s.spaces.set! ns space }, id)

def templateNew (s : State) (owner name : Nat) : State × Nat := newAssociated s owner name

def delims (s : State) (owner left right : Nat) : State × Nat :=
  let textID := (instanceAt s owner).textID
  let change (t : Template) := if t.textID == textID then { t with left, right } else t
  ({ s with instances := s.instances.map change,
             hidden := s.hidden.map (fun (id, t) => (id, change t)) }, owner)

def checkCanParse (s : State) (owner : Nat) : Option String :=
  if owner != 0 && s.spaces[(instanceAt s owner).namespaceID]!.escaped then
    some "html/template: cannot Parse after Execute"
  else none

def must (owner error : Nat) : Except Nat Nat :=
  if error == 0 then .ok owner else .error error

def markEscaped (s : State) (owner : Nat) : State :=
  let ns := (instanceAt s owner).namespaceID
  { s with spaces := s.spaces.set! ns { s.spaces[ns]! with escaped := true } }

theorem new_returnsFresh (s : State) (name : Nat) : (new s name).2 = s.instances.size := rfl

theorem lookup_empty (name : Nat) : lookup {} 0 name = 0 := rfl

theorem templates_empty : templates {} 0 = [] := by simp [templates, instanceAt]

theorem newAssociated_returnsFresh (s : State) (owner name : Nat) :
    (newAssociated s owner name).2 = s.instances.size := rfl

theorem templateNew_returnsFresh (s : State) (owner name : Nat) :
    (templateNew s owner name).2 = s.instances.size := rfl

theorem delims_returnsOwner (s : State) (owner left right : Nat) :
    (delims s owner left right).2 = owner := rfl

theorem checkCanParse_nil (s : State) : checkCanParse s 0 = none := rfl

theorem must_success (owner : Nat) : must owner 0 = .ok owner := rfl

end GoLean.Html.Template.Association
