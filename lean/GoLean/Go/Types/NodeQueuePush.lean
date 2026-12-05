namespace GoLean.Go.Types.NodeQueuePush

inductive Outcome (State : Type) where
  | returned (state : State)
  | panicked (message : String) (state : State)

/-- The pinned body neither reads its receiver nor examines the argument.
    Model the panic together with the externally observable state. -/
def push {State Argument : Type} (state : State) (_ : Argument) : Outcome State :=
  .panicked "unreachable" state

theorem always_panics {State Argument : Type} (state : State) (arg : Argument) :
    push state arg = .panicked "unreachable" state := rfl

end GoLean.Go.Types.NodeQueuePush
