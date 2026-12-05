namespace GoLean.Errors

/-- An error interface slot carries a fixture identity or is nil. A nonnil
slice tracks its backing storage identity independently of its contents. -/
structure ErrorSlice where
  backing : Nat
  capacity : Nat
  slots : List (Option Nat)

inductive JoinReceiver where
  | nilPointer
  | header (slice : Option ErrorSlice)

/-- Go reads and returns the stored slice descriptor on a nonnil receiver. -/
def joinErrorUnwrap (receiver : JoinReceiver) : Option (Option ErrorSlice) :=
  match receiver with
  | .nilPointer => none
  | .header slice => some slice

theorem joinErrorUnwrap_nil : joinErrorUnwrap .nilPointer = none := rfl

theorem joinErrorUnwrap_header (slice : Option ErrorSlice) :
    joinErrorUnwrap (.header slice) = some slice := rfl

end GoLean.Errors
