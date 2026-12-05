namespace GoLean.Database.Sql.Driver

inductive ValuerResult where
  | nullValue
  | returned (value : Int) (failed : Bool)
  | panicked

/-- Only nil pointers with a value-method implementation are intercepted. -/
def callValuerValue (nilPointer elementImplements : Bool)
    (invoke : Unit → ValuerResult) : ValuerResult :=
  if nilPointer && elementImplements then .nullValue else invoke ()

theorem callValuerValue_nil (invoke : Unit → ValuerResult) :
    callValuerValue true true invoke = .nullValue := rfl

theorem callValuerValue_pointerMethod (invoke : Unit → ValuerResult) :
    callValuerValue true false invoke = invoke () := rfl

end GoLean.Database.Sql.Driver
