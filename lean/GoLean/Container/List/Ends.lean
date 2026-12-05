namespace GoLean.Container.LinkedList

structure EndFields where
  length : Int
  next : Nat
  prev : Nat

/-- Pointer token zero represents nil, and an absent result represents panic.
Go 1.27.0, src/container/list/list.go:69–81. -/
def listFront : Option EndFields → Option Nat
  | none => none
  | some fields => some (if fields.length = 0 then 0 else fields.next)

def listBack : Option EndFields → Option Nat
  | none => none
  | some fields => some (if fields.length = 0 then 0 else fields.prev)

theorem listFront_spec (l : Option EndFields) :
    listFront l = l.map (fun h => if h.length = 0 then 0 else h.next) := by
  cases l <;> rfl

theorem listBack_spec (l : Option EndFields) :
    listBack l = l.map (fun h => if h.length = 0 then 0 else h.prev) := by
  cases l <;> rfl

end GoLean.Container.LinkedList
