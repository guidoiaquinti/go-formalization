namespace GoLean.Errors

/-- An absent receiver pointer panics when Go reads the single string field. -/
def errorStringError (receiver : Option (List UInt8)) : Option (List UInt8) :=
  match receiver with
  | none => none
  | some text => some text

theorem errorStringError_nil : errorStringError none = none := rfl

theorem errorStringError_exact (text : List UInt8) :
    errorStringError (some text) = some text := rfl

end GoLean.Errors
