namespace GoLean.Hash.Adler32

/-- An absent digest represents a nil pointer receiver. An absent return from
an operation that reads or writes the digest represents a panic. -/
abbrev Digest := Option UInt32

/-- Go 1.27.0, src/hash/adler32/adler32.go:38. -/
def reset : Digest → Digest
  | none => none
  | some _ => some 1

/-- Go 1.27.0, src/hash/adler32/adler32.go:121. -/
def sum32 : Digest → Option UInt32
  | none => none
  | some state => some state

def size (_ : Digest) : Nat := 4

def blockSize (_ : Digest) : Nat := 4

theorem reset_initial (state : UInt32) : reset (some state) = some 1 := rfl
theorem reset_nil : reset none = none := rfl
theorem sum32_current (state : UInt32) : sum32 (some state) = some state := rfl
theorem sum32_nil : sum32 none = none := rfl
theorem size_fixed (d : Digest) : size d = 4 := rfl
theorem blockSize_fixed (d : Digest) : blockSize d = 4 := rfl

end GoLean.Hash.Adler32
