import GoLean.Hash.CRC32.Generic

namespace GoLean.Hash.CRC32

/-- Go 1.27.0, src/hash/crc32/crc32.go:249–258. Model the IEEE checksum
through the portable byte recurrence over the serialized table. -/
def tableSum (table : Option Table) : UInt32 :=
  let bytes := table.elim [] fun words =>
    (List.finRange 256).flatMap fun i =>
      let word := words i.val.toUInt8
      [(word >>> 24).toUInt8, (word >>> 16).toUInt8, (word >>> 8).toUInt8, word.toUInt8]
  (simpleUpdate 0 (some (simpleMakeTable 0xedb88320)) bytes).getD 0

theorem tableSum_nil : tableSum none = 0 := rfl

/-- All 256 words appear in index order, with the most significant
base-256 digit first in each word. -/
theorem tableSum_bytes (table : Table) :
    tableSum (some table) =
      let bytes := (List.finRange 256).flatMap fun i =>
        [3, 2, 1, 0].map fun digit =>
          UInt8.ofNat ((table i.val.toUInt8).toNat / 256 ^ digit)
      (simpleUpdate 0 (some (simpleMakeTable 0xedb88320)) bytes).getD 0 := by
  unfold tableSum
  dsimp only [Option.elim_some]
  congr 2
  congr 1
  funext i
  have byteAt (word shift : UInt32) :
      (word >>> shift).toUInt8 = UInt8.ofNat (word.toNat / 2 ^ (shift.toNat % 32)) := by
    apply UInt8.toNat_inj.mp
    simp [UInt32.toNat_shiftRight, Nat.shiftRight_eq_div_pow]
  simp [byteAt]

end GoLean.Hash.CRC32
