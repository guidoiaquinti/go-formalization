namespace GoLean.Errors

/-- An interface value with dynamic type `*errorString`, represented by
    its allocation identity and the raw bytes of the stored string. -/
structure ErrorString where
  identity : Nat
  text : List UInt8

/-- Go 1.27.0 errors/errors.go:64–66. Allocate a fresh `errorString`
    and return its pointer through the error interface. The input state
    supplies the next unused abstract allocation identity. -/
def newError (next : Nat) (text : List UInt8) : ErrorString × Nat :=
  (⟨next, text⟩, next + 1)

theorem newError_preserves_text (next : Nat) (text : List UInt8) :
    (newError next text).1.text = text := rfl

theorem newError_successive_distinct (next : Nat) (firstText secondText : List UInt8) :
    (newError next firstText).1.identity ≠
      (newError (newError next firstText).2 secondText).1.identity :=
  Nat.ne_of_lt (Nat.lt_succ_self next)

end GoLean.Errors
