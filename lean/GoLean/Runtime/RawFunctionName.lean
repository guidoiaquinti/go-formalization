namespace GoLean.Runtime.RawFunctionName

/-- Go 1.27.0, runtime/symtab.go. A valid function descriptor
selects a NUL-terminated name from moduledata. Index zero is reserved. -/
def funcname (valid : Bool) (offset : Nat) (table : List Nat) : List Nat :=
  if !valid || offset == 0 then []
  else (table.drop offset).takeWhile (· != 0)

theorem funcname_invalid (offset : Nat) (table : List Nat) :
    funcname false offset table = [] := by simp [funcname]

theorem funcname_zero (valid : Bool) (table : List Nat) :
    funcname valid 0 table = [] := by simp [funcname]

theorem funcname_bytes (before name after : List Nat) (nonzero : before.length ≠ 0)
    (raw : ∀ b ∈ name, (b != 0) = true) :
    funcname true before.length (before ++ name ++ 0 :: after) = name := by
  simp only [funcname, Bool.not_true, Bool.false_or, beq_iff_eq, nonzero, ite_false]
  rw [List.append_assoc, List.drop_left]
  simp [List.takeWhile_append_of_pos raw]

end GoLean.Runtime.RawFunctionName
