namespace GoLean.Go.Types.Instantiate

inductive Outcome where
  | badOrigin
  | emptyArguments
  | notGeneric
  | wrongCount
  | invalidArgument (index : Nat)
  | wrongCountPanic
  | instanceOf (kind : Nat) (args : List Nat)

/-- Go 1.27.0 src/go/types/instantiate.go:54–79 and instance's arity
checks for aliases and signatures. Argument satisfaction is supplied
by the constraint checker. Kind 0 is an unsupported origin, kind 1 a
named type, kind 2 an alias, and kind 3 a signature. -/
def instantiate (kind arity : Nat) (args : List Nat) (validate : Bool)
    (satisfied : List Bool) : Outcome :=
  if kind = 0 then .badOrigin
  else if args.isEmpty then .emptyArguments
  else if validate then
    if arity = 0 then .notGeneric
    else if args.length != arity then .wrongCount
    else match satisfied.idxOf? false with
      | some index => .invalidArgument index
      | none => .instanceOf kind args
  else if kind != 1 && args.length != arity then .wrongCountPanic
  else .instanceOf kind args

theorem instantiate_empty (kind arity : Nat) (validate : Bool) (satisfied : List Bool)
    (supported : kind ≠ 0) :
    instantiate kind arity [] validate satisfied = .emptyArguments := by
  simp [instantiate, supported]

theorem instantiate_argumentOrder :
    instantiate 1 2 [3, 4] true [true, false] = .invalidArgument 1 := rfl

end GoLean.Go.Types.Instantiate
