namespace GoLean.Encoding.Json.PointerTracking

structure Key where
  type : Nat
  address : Nat
  length : Nat
deriving DecidableEq, Inhabited

abbrev Seen := Option (List Key)

def visitPointer (seen : Seen) (key : Key) : Bool × Seen :=
  let keys := seen.getD []
  if keys.contains key then (true,seen) else (false,some (key :: keys))

def leavePointer (seen : Seen) (key : Key) : Seen :=
  seen.map (fun keys => keys.filter (· != key))

theorem visitPointer_seen (key : Key) : visitPointer (some [key]) key = (true,some [key]) := by
  simp [visitPointer]

theorem leavePointer_nil (key : Key) : leavePointer none key = none := rfl

end GoLean.Encoding.Json.PointerTracking
