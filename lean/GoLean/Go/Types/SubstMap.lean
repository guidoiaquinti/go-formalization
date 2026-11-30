namespace GoLean.Go.Types.SubstMap

inductive Argument where
  | absent
  | value (id : Nat)

abbrev Map := List (Nat × Argument)

private def insert (m : Map) (key : Nat) (value : Argument) : Map :=
  (key, value) :: m.filter (fun entry => entry.1 != key)

/-- The length assertion rejects mismatched parameter and argument lists. -/
def makeSubstMap (parameters : List Nat) (arguments : List Argument) : Option Map :=
  if parameters.length = arguments.length then
    some ((parameters.zip arguments).foldl (fun m (k, a) => insert m k a) [])
  else none

def makeRenameMap (source target : List Nat) : Option Map :=
  makeSubstMap source (target.map Argument.value)

def empty (m : Map) : Bool := m.isEmpty

def lookup (m : Map) (key : Nat) : Nat :=
  match m.find? (fun entry => entry.1 == key) with
  | some (_, .value id) => id
  | _ => key

theorem makeSubstMap_mismatched (keys : List Nat) (args : List Argument)
    (h : keys.length ≠ args.length) : makeSubstMap keys args = none := by
  simp [makeSubstMap, h]

theorem makeRenameMap_single (key value : Nat) :
    makeRenameMap [key] [value] = some [(key, .value value)] := rfl

theorem empty_nil : empty [] = true := rfl

theorem lookup_absent (key : Nat) : lookup [(key, .absent)] key = key := by
  simp [lookup]

theorem lookup_last_write (m : Map) (key first last : Nat) :
    lookup (insert (insert m key (.value first)) key (.value last)) key = last := by
  simp [lookup, insert]

end GoLean.Go.Types.SubstMap
