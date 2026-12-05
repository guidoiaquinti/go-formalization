import GoLean.Go.Types.ValidName

namespace GoLean.Reflect.ValidFieldName

open GoLean.Go.Types.ValidName (isValidName)

/-- Go 1.27.0, src/reflect/type.go:2181–2203. Field names use the
same byte-decoded identifier grammar as go/types.isValidName, but
reject an empty input. Each following rune may be a decimal digit. -/
def isValidFieldName (bytes : List Nat) : Bool :=
  !bytes.isEmpty && isValidName bytes

theorem isValidFieldName_empty : isValidFieldName [] = false := rfl

theorem isValidFieldName_nonempty (lead : Nat) (rest : List Nat) :
    isValidFieldName (lead :: rest) = isValidName (lead :: rest) := rfl

theorem isValidFieldName_digit_positions :
    isValidFieldName [57] = false ∧ isValidFieldName [95,57] = true := by decide

theorem isValidFieldName_keyword :
    isValidFieldName [118,97,114] = true := by decide

end GoLean.Reflect.ValidFieldName
