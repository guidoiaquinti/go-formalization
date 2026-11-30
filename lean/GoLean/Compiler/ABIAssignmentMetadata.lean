namespace GoLean.Compiler.ABIAssignmentMetadata

/-- Raw slice contents, capacity, and nilness of a stored assignment list.
    The Go observer additionally tests identity with the original backing. -/
structure Assignments where
  offsets : List Int
  capacity : Nat
  nilSlice : Bool

structure AssignmentInfo where
  incoming : Assignments
  outgoing : Assignments

/-- Go 1.27.0 cmd/compile/internal/abi/abiutils.go:43–65. -/
def inParams (a : AssignmentInfo) : Assignments := a.incoming
def outParams (a : AssignmentInfo) : Assignments := a.outgoing
def inParam (a : AssignmentInfo) (i : Nat) : Option Int := a.incoming.offsets[i]?
def outParam (a : AssignmentInfo) (i : Nat) : Option Int := a.outgoing.offsets[i]?

/-- For a stack-assigned parameter only, abiutils.go:106–111. -/
def assignmentOffset (offset : Int) : Int := offset

/-- Ordinary bounded register counts and byte-sized identifiers. -/
def registerString (integer floating reg : Nat) : String :=
  if reg < integer then "I" ++ toString reg
  else if reg < integer + floating then "F" ++ toString (reg - integer)
  else "<?>" ++ toString reg

private def sample : AssignmentInfo := ⟨⟨[5, 7], 3, false⟩, ⟨[9], 1, false⟩⟩

theorem inParams_incoming (a : AssignmentInfo) : inParams a = a.incoming := rfl
theorem outParams_outgoing (a : AssignmentInfo) : outParams a = a.outgoing := rfl
theorem inParam_second : inParam sample 1 = some 7 := rfl
theorem outParam_first : outParam sample 0 = some 9 := rfl
theorem assignmentOffset_value (x : Int) : assignmentOffset x = x := rfl
theorem registerString_boundaries :
    registerString 4 3 3 = "I3" ∧ registerString 4 3 4 = "F0" ∧
      registerString 4 3 7 = "<?>7" := by decide

end GoLean.Compiler.ABIAssignmentMetadata
