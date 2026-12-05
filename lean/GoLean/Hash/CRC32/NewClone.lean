namespace GoLean.Hash.CRC32.NewClone

/-- Pointer identity is represented by a token. Zero denotes nil and one
denotes IEEETable, distinct from an equal-content table at another address. -/
structure DigestState where
  word : UInt32
  table : Nat

/-- Go 1.27.0, src/hash/crc32/crc32.go:146–151. The Boolean tracks whether
the IEEE implementation has been initialized. -/
def newDigest (table : Nat) (ieeeReady : Bool) : DigestState × Bool :=
  if table == 1 then (⟨0, table⟩, true) else (⟨0, table⟩, ieeeReady)

/-- Go 1.27.0, src/hash/crc32/crc32.go:158. -/
def newIEEE (ieeeReady : Bool) : DigestState × Bool :=
  newDigest 1 ieeeReady

/-- Go 1.27.0, src/hash/crc32/crc32.go:197–200. Absence models the nil
receiver panic. Storage independence and the nil error are observed in Go. -/
def clone : Option DigestState → Option DigestState
  | none => none
  | some original => some ⟨original.word, original.table⟩

theorem newDigest_spec (table : Nat) (ieeeReady : Bool) :
    newDigest table ieeeReady = (⟨0, table⟩, ieeeReady || decide (table = 1)) := by
  by_cases same : table = 1 <;> simp [newDigest, same]

theorem newIEEE_spec (ieeeReady : Bool) : newIEEE ieeeReady = (⟨0, 1⟩, true) := rfl

theorem clone_spec (state : Option DigestState) : clone state = state := by
  cases state with
  | none => rfl
  | some state => cases state <;> rfl

end GoLean.Hash.CRC32.NewClone
