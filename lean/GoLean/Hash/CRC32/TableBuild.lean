import GoLean.Hash.CRC32.Generic

namespace GoLean.Hash.CRC32

/-- Go 1.27.0, src/hash/crc32/crc32_generic.go:28–40.
    Every entry of a present destination is overwritten. A nil destination
    panics on the first write, represented by the absent result. -/
def simplePopulateTable (poly : UInt32) (destination : Option Table) : Option Table :=
  destination.map fun _ => simpleMakeTable poly

theorem simplePopulateTable_nil (poly : UInt32) :
    simplePopulateTable poly none = none := rfl

theorem simplePopulateTable_entries (poly : UInt32) (old : Table) :
    simplePopulateTable poly (some old) =
      some (fun index => UInt32.ofNat (reflectedRemainder poly.toNat 8 index.toNat)) := by
  change some (simpleMakeTable poly) = _
  congr 1
  funext index
  rw [← simpleMakeTable_remainder, UInt32.ofNat_toNat]

abbrev SlicingTable := Fin 8 → Table

private def slicingEntry (initial : Table) (index : UInt8) : Nat → UInt32
  | 0 => initial index
  | row + 1 =>
    let previous := slicingEntry initial index row
    initial previous.toUInt8 ^^^ (previous >>> 8)

/-- Go 1.27.0, src/hash/crc32/crc32_generic.go:60–72.
    The initial row is populated before later rows consume it. -/
def slicingMakeTable (poly : UInt32) : SlicingTable :=
  let initial := (simplePopulateTable poly (some (fun _ => 0))).getD (fun _ => 0)
  fun row index => slicingEntry initial index row.val

private def zeroByteRemainder (poly value : Nat) : Nat → Nat
  | 0 => value
  | row + 1 =>
    let previous := zeroByteRemainder poly value row
    reflectedRemainder poly 8 (previous % 256) ^^^ (previous / 256)

private theorem slicingEntry_remainder (poly : UInt32) (index : UInt8) (row : Nat) :
    (slicingEntry (simpleMakeTable poly) index row).toNat =
      zeroByteRemainder poly.toNat (reflectedRemainder poly.toNat 8 index.toNat) row := by
  induction row with
  | zero => exact simpleMakeTable_remainder poly index
  | succ row ih =>
    simp [slicingEntry, zeroByteRemainder, simpleMakeTable_remainder, ih,
      Nat.shiftRight_eq_div_pow]

/-- Every indexed result is the initial reflected remainder advanced by one
    zero byte for each prior row, using base-256 digits to split the state. -/
theorem slicingMakeTable_entries (poly : UInt32) (row : Fin 8) (index : UInt8) :
    (slicingMakeTable poly row index).toNat =
      zeroByteRemainder poly.toNat (reflectedRemainder poly.toNat 8 index.toNat) row.val :=
  slicingEntry_remainder poly index row.val

end GoLean.Hash.CRC32
