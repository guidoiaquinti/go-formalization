namespace GoLean.Go.Types.LookupFieldOrMethod

structure Candidate where
  method : Bool
  path : List Nat
  indirect : Bool
  pointerReceiver : Bool

inductive Result where
  | none
  | unavailable
  | ambiguous (path : List Nat)
  | found (candidate : Candidate)
  deriving Inhabited

private def shallow : List (List Candidate) → Result
  | [] => .none
  | [] :: rest => shallow rest
  | [candidate] :: _ => .found candidate
  | (_ :: second :: _) :: _ => .ambiguous second.path

/-- Go 1.27.0 src/go/types/lookup.go:88–135 and lookupFieldOrMethodImpl.
Levels contain name-matching candidates, including field and method paths. -/
def lookupFieldOrMethod (blank namedPointer addressable : Bool)
    (levels : List (List Candidate)) : Result :=
  if blank then .none
  else match shallow levels with
    | .found candidate =>
      if candidate.method && namedPointer then .none
      else if candidate.pointerReceiver && !candidate.indirect && !addressable then .unavailable
      else .found candidate
    | result => result

theorem lookupFieldOrMethod_blank (namedPointer addressable : Bool) (levels : List (List Candidate)) :
    lookupFieldOrMethod true namedPointer addressable levels = .none := rfl

theorem lookupFieldOrMethod_unavailable (path : List Nat) (deeper : List (List Candidate)) :
    lookupFieldOrMethod false false false ([⟨true, path, false, true⟩] :: deeper) = .unavailable := rfl

structure SelectionView where
  receiver : Nat
  method : Bool
  path : List Nat
  indirect : Bool

/-- Go 1.27.0 src/go/types/lookup.go:40–54. The option carries the
success flag and selection; all field-or-method failures use the zero result. -/
def lookupSelection (receiver : Nat) (blank namedPointer addressable : Bool)
    (levels : List (List Candidate)) : Option SelectionView :=
  match lookupFieldOrMethod blank namedPointer addressable levels with
  | .found candidate => some ⟨receiver, candidate.method, candidate.path, candidate.indirect⟩
  | _ => none

theorem lookupSelection_success (receiver : Nat) (blank namedPointer addressable : Bool)
    (levels : List (List Candidate)) (candidate : Candidate)
    (found : lookupFieldOrMethod blank namedPointer addressable levels = .found candidate) :
    lookupSelection receiver blank namedPointer addressable levels =
      some ⟨receiver, candidate.method, candidate.path, candidate.indirect⟩ := by
  simp [lookupSelection, found]

theorem lookupSelection_blank (receiver : Nat) (namedPointer addressable : Bool)
    (levels : List (List Candidate)) :
    lookupSelection receiver true namedPointer addressable levels = none := rfl

end GoLean.Go.Types.LookupFieldOrMethod
