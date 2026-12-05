namespace GoLean.Go.Types.NewMethodSet

structure Candidate where
  name : Nat
  path : List Nat
  pointerReceiver : Bool
  indirect : Bool
  multiple : Bool := false

structure Level where
  fields : List Nat
  methods : List Candidate

private def resolve (name : Nat) : List Level → Option Candidate
  | [] => none
  | level :: rest =>
    if level.fields.contains name then none
    else match level.methods.filter (fun m => m.name == name) with
      | [] => resolve name rest
      | [m] => if !m.multiple && (!m.pointerReceiver || m.indirect) then some m else none
      | _ => none

/-- Go 1.27.0 src/go/types/methodset.go:72–208. The ordered names
and breadth-first observations already incorporate named-type cycle checks
and embedding consolidation. A field or unavailable method shadows deeper
candidates, and multiple candidates at the first matching depth collide. -/
def newMethodSet (excluded : Bool) (names : List Nat) (levels : List Level) : List Candidate :=
  if excluded then [] else names.filterMap (fun name => resolve name levels)

theorem newMethodSet_excluded (names : List Nat) (levels : List Level) :
    newMethodSet true names levels = [] := rfl

theorem newMethodSet_field (name : Nat) (methods : List Candidate) (levels : List Level) :
    newMethodSet false [name] (⟨[name], methods⟩ :: levels) = [] := by
  simp [newMethodSet, resolve]

end GoLean.Go.Types.NewMethodSet
