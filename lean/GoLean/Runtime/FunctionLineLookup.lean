namespace GoLean.Runtime.FunctionLineLookup

/-- File/line lookup after projecting the two PC stream lookups and filename lookup. -/
def functionLine (valid : Bool) (file line : Int) (tableBytes : Nat)
    (filename : List Nat) : List Nat × Int :=
  if !valid || file == -1 || line == -1 || decide ((tableBytes : Int) ≤ file) then
    ([63], 0)
  else (filename, line)

theorem functionLine_no_descriptor (file line : Int) (size : Nat) (name : List Nat) :
    functionLine false file line size name = ([63], 0) := by
  simp [functionLine]

theorem functionLine_no_file (valid : Bool) (line : Int) (size : Nat) (name : List Nat) :
    functionLine valid (-1) line size name = ([63], 0) := by
  simp [functionLine]

theorem functionLine_no_line (valid : Bool) (file : Int) (size : Nat) (name : List Nat) :
    functionLine valid file (-1) size name = ([63], 0) := by
  simp [functionLine]

theorem functionLine_outside (valid : Bool) (file line : Int) (size : Nat)
    (name : List Nat) (outside : (size : Int) ≤ file) :
    functionLine valid file line size name = ([63], 0) := by
  simp [functionLine, outside]

theorem functionLine_resolved (file line : Int) (size : Nat) (name : List Nat)
    (hasFile : file ≠ -1) (hasLine : line ≠ -1) (inside : file < size) :
    functionLine true file line size name = (name, line) := by
  simp [functionLine, hasFile, hasLine, Int.not_le.mpr inside]

end GoLean.Runtime.FunctionLineLookup
