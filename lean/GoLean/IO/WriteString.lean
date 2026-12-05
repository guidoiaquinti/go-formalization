namespace GoLean.IO

/-- Go 1.27.0 io/io.go:314–319. A Go string is represented by its
raw bytes, including values that do not encode valid UTF-8. -/
def writeString (payload : List Nat) (stringWriter : Option (List Nat → α))
    (write : List Nat → α) : α :=
  match stringWriter with
  | some callback => callback payload
  | none => write payload

theorem writeString_prefersString (payload : List Nat) (writeStringMethod write : List Nat → α) :
    writeString payload (some writeStringMethod) write = writeStringMethod payload := rfl

theorem writeString_fallback (payload : List Nat) (write : List Nat → α) :
    writeString payload none write = write payload := rfl

end GoLean.IO
