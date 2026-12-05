import GoLean.Encoding.Gob.GobEncoderTypeString
import Init.Data.BitVec.Basic

namespace GoLean.Encoding.Gob

structure LocalEncoderEntry where
  identity : Nat
  descriptor : GobEncoderDisplayDescriptor

/-- Go 1.27.0 encoding/gob/type.go:197–205 and 336–340. The new
    descriptor starts with ID zero, so setTypeId assigns the old table
    length converted to the signed ID word and appends the same entry. -/
def gobNewEncoderType (name : List UInt8) (table : List LocalEncoderEntry) :
    LocalEncoderEntry × List LocalEncoderEntry :=
  let entry : LocalEncoderEntry :=
    ⟨table.length, ⟨name, (BitVec.ofNat 32 table.length).toInt⟩⟩
  (entry, table ++ [entry])

theorem gobNewEncoderType_result (name : List UInt8) (table : List LocalEncoderEntry) :
    let (entry, after) := gobNewEncoderType name table
    entry.descriptor = ⟨name, (BitVec.ofNat 32 table.length).toInt⟩ ∧
      after = table ++ [entry] := by
  exact ⟨rfl, rfl⟩

theorem gobNewEncoderType_consecutive (name : List UInt8) (table : List LocalEncoderEntry) :
    let (first, after) := gobNewEncoderType name table
    let (second, _) := gobNewEncoderType name after
    second.identity = first.identity + 1 := by
  simp [gobNewEncoderType]

theorem gobNewEncoderType_fresh (name : List UInt8) (table : List LocalEncoderEntry)
    (prior : LocalEncoderEntry) (below : prior.identity < table.length) :
    (gobNewEncoderType name table).1.identity ≠ prior.identity := by
  exact Nat.ne_of_gt below

end GoLean.Encoding.Gob
