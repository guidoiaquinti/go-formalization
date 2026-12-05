namespace GoLean.Go.Types.CheckerRecordBuiltin

inductive Expression where
  | identifier (node : Nat)
  | qualified (node qualifier selected : Nat)
  | parenthesized (node : Nat) (child : Expression)

structure TypeAndValue where
  mode : Nat
  type : Nat
  value : Nat
  deriving DecidableEq, Repr

abbrev Records := Option (List (Nat × TypeAndValue))

def builtinRecord (signature : Nat) : TypeAndValue :=
  ⟨2, signature, 0⟩

private def record (table : Records) (node signature : Nat) : Records :=
  table.map (fun entries =>
    (node, builtinRecord signature) :: entries.filter (fun entry => entry.1 != node))

/-- Go 1.27.0, go/types/recording.go:59–93. Write the supplied
signature in builtin mode with no value. Follow parentheses to an
identifier or selector. Selector children are not visited. -/
def checkerRecordBuiltinType (table : Records) (signature : Nat) : Expression → Records
  | .identifier node | .qualified node _ _ => record table node signature
  | .parenthesized node child => checkerRecordBuiltinType (record table node signature) signature child

theorem checkerRecordBuiltinType_identifier (table : List (Nat × TypeAndValue)) (node signature : Nat) :
    checkerRecordBuiltinType (some table) signature (.identifier node) =
      some ((node, builtinRecord signature) :: table.filter (fun entry => entry.1 != node)) := rfl

theorem checkerRecordBuiltinType_qualified (table : List (Nat × TypeAndValue))
    (node qualifier selected signature : Nat) :
    checkerRecordBuiltinType (some table) signature (.qualified node qualifier selected) =
      some ((node, builtinRecord signature) :: table.filter (fun entry => entry.1 != node)) := rfl

theorem checkerRecordBuiltinType_parentheses (table : List (Nat × TypeAndValue))
    (node signature : Nat) (child : Expression) :
    checkerRecordBuiltinType (some table) signature (.parenthesized node child) =
      checkerRecordBuiltinType
        (some ((node, builtinRecord signature) :: table.filter (fun entry => entry.1 != node))) signature child := rfl

theorem checkerRecordBuiltinType_disabled (signature : Nat) (expression : Expression) :
    checkerRecordBuiltinType none signature expression = none := by
  induction expression with
  | identifier node => rfl
  | qualified node qualifier selected => rfl
  | parenthesized node child ih => exact ih

end GoLean.Go.Types.CheckerRecordBuiltin
