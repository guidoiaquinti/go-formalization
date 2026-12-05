import Init.Data.BitVec.Basic

namespace GoLean.Go.Build.Constraint

/-- Go 1.27.0 go/build/constraint/expr.go:140–147.
The receiver contains a byte offset and the unmodified error bytes. -/
def syntaxError (receiver : Option (Int × List (BitVec 8))) : Except Unit (List (BitVec 8)) :=
  match receiver with
  | none => .error ()
  | some (_, message) => .ok message

theorem syntaxError_message (offset : Int) (message : List (BitVec 8)) :
    syntaxError (some (offset, message)) = .ok message := rfl

theorem syntaxError_nil : syntaxError none = .error () := rfl

end GoLean.Go.Build.Constraint
