namespace GoLean.Encoding.Gob

structure GobError (Payload : Type) where
  err : Payload

inductive ErrorCall (Payload : Type) where
  | returned
  | panicked (wrapped : GobError Payload)

/-- Go 1.27.0 encoding/gob/error.go:28–30. Wrap the error interface
    without inspecting its dynamic value and panic with that wrapper. -/
def gobErrorPanic {Payload : Type} (err : Payload) : ErrorCall Payload :=
  .panicked ⟨err⟩

theorem gobErrorPanic_exact {Payload : Type} (err : Payload) :
    gobErrorPanic err = .panicked ⟨err⟩ := rfl

end GoLean.Encoding.Gob
