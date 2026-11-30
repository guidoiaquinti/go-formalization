namespace GoLean.Encoding.Json.WrappedErrors

abbrev Bytes := List Nat

structure Cause where
  identity : Nat
  text : Option Bytes

structure IOError where
  action : Bytes
  err : Cause

structure NumError where
  accessor : Bytes
  value : Bytes
  err : Cause

private def bytes (value : String) : Bytes := value.toUTF8.data.toList.map UInt8.toNat

/-- Go 1.27.0 encoding/json/jsontext/errors.go:26–28. Option failure
represents a receiver dereference or error callback panic. -/
def ioErrorError (receiver : Option IOError) : Option Bytes := do
  let value ← receiver
  let cause ← value.err.text
  return bytes "jsontext: " ++ value.action ++ bytes " error: " ++ cause

/-- Go 1.27.0 encoding/json/jsontext/errors.go:29–31. -/
def ioErrorUnwrap (receiver : Option IOError) : Option Nat :=
  receiver.map fun error => error.err.identity

/-- Go 1.27.0 encoding/json/jsontext/errors.go:39–41. -/
def numErrorError (receiver : Option NumError) : Option Bytes := do
  let value ← receiver
  let cause ← value.err.text
  return bytes "jsontext.Token(" ++ value.value ++ bytes ")." ++ value.accessor ++ bytes " error: " ++ cause

/-- Go 1.27.0 encoding/json/jsontext/errors.go:42–44. -/
def numErrorUnwrap (receiver : Option NumError) : Option Nat :=
  receiver.map fun error => error.err.identity

/-- Go 1.27.0 encoding/json/jsontext/errors.go:143–145.
The projection of a SyntacticError receiver only needs its Err field. -/
def syntacticErrorUnwrap (receiver : Option Cause) : Option Nat :=
  receiver.map Cause.identity

inductive InterfaceKind where
  | ioError
  | nilIOError
  | wrappedIOError
  | other
  | nilInterface

/-- Go 1.27.0 encoding/json/jsontext/export.go:88–91. A typed nil
has the same dynamic type as a nonnil pointer. -/
def isIOError : InterfaceKind → Bool
  | .ioError | .nilIOError => true
  | _ => false

theorem ioErrorError_fields (action causeBytes : Bytes) (id : Nat) :
    ioErrorError (some ⟨action, ⟨id, some causeBytes⟩⟩) =
      some (bytes "jsontext: " ++ action ++ bytes " error: " ++ causeBytes) := rfl

theorem ioErrorUnwrap_identity (error : IOError) :
    ioErrorUnwrap (some error) = some error.err.identity := rfl

theorem numErrorError_fields (accessor value causeBytes : Bytes) (id : Nat) :
    numErrorError (some ⟨accessor, value, ⟨id, some causeBytes⟩⟩) =
      some (bytes "jsontext.Token(" ++ value ++ bytes ")." ++ accessor ++ bytes " error: " ++ causeBytes) := rfl

theorem numErrorUnwrap_identity (error : NumError) :
    numErrorUnwrap (some error) = some error.err.identity := rfl

theorem syntacticErrorUnwrap_identity (cause : Cause) :
    syntacticErrorUnwrap (some cause) = some cause.identity := rfl

theorem isIOError_directOnly :
    isIOError .nilIOError = true ∧ isIOError .wrappedIOError = false := ⟨rfl, rfl⟩

end GoLean.Encoding.Json.WrappedErrors
