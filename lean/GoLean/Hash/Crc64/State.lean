namespace GoLean.Hash.Crc64

/-- Absent digests represent typed nil receivers. The table value models the
stored pointer identity, including a possible nil table. -/
abbrev Digest (Table : Type) := Option (BitVec 64 × Table)

/-- Go 1.27.0 hash/crc64/crc64.go:98. -/
def newDigest (table : Table) : Digest Table := some (0, table)

/-- Go 1.27.0 hash/crc64/crc64.go:100. -/
def size (_ : Digest Table) : Nat := 8

/-- Go 1.27.0 hash/crc64/crc64.go:102. -/
def blockSize (_ : Digest Table) : Nat := 1

/-- Go 1.27.0 hash/crc64/crc64.go:104. Absence denotes a panic. -/
def reset (digest : Digest Table) : Digest Table :=
  digest.map fun (_, table) => (0, table)

/-- Go 1.27.0 hash/crc64/crc64.go:190. Absence denotes a panic. -/
def sum64 (digest : Digest Table) : Option (BitVec 64) :=
  digest.map Prod.fst

theorem newDigest_state (table : Table) : newDigest table = some (0, table) := rfl
theorem size_fixed (digest : Digest Table) : size digest = 8 := rfl
theorem blockSize_fixed (digest : Digest Table) : blockSize digest = 1 := rfl
theorem reset_state (word : BitVec 64) (table : Table) :
    reset (some (word, table)) = some (0, table) := rfl
theorem reset_nil : reset (none : Digest Table) = none := rfl
theorem sum64_state (word : BitVec 64) (table : Table) :
    sum64 (some (word, table)) = some word := rfl
theorem sum64_nil : sum64 (none : Digest Table) = none := rfl

end GoLean.Hash.Crc64
