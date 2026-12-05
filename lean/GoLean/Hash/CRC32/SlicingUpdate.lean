import GoLean.Hash.CRC32.TableBuild

namespace GoLean.Hash.CRC32

private def littleWord (bytes : List UInt8) : UInt32 :=
  (bytes.take 4).foldr (fun byte word => (word <<< 8) ||| byte.toUInt32) 0

private def groupStep (table : SlicingTable) (state : UInt32) (bytes : List UInt8) : UInt32 :=
  let word := state ^^^ littleWord bytes
  table 0 (bytes[7]?.getD 0) ^^^ table 1 (bytes[6]?.getD 0) ^^^
    table 2 (bytes[5]?.getD 0) ^^^ table 3 (bytes[4]?.getD 0) ^^^
    table 4 (word >>> 24).toUInt8 ^^^ table 5 (word >>> 16).toUInt8 ^^^
    table 6 (word >>> 8).toUInt8 ^^^ table 7 word.toUInt8

private def runGroups (table : SlicingTable) : Nat → UInt32 → List UInt8 → UInt32 × List UInt8
  | 0, state, bytes => (state, bytes)
  | fuel + 1, state, bytes =>
    if 8 < bytes.length then
      runGroups table fuel (groupStep table state bytes) (bytes.drop 8)
    else (state, bytes)

/-- Go 1.27.0, src/hash/crc32/crc32_generic.go:75–92.
    A nil table is unused on empty input; any nonempty input causes panic. -/
def slicingUpdate (initial : UInt32) (table : Option SlicingTable) (bytes : List UInt8) :
    Option UInt32 :=
  if bytes.isEmpty then some initial
  else
    table.bind fun table =>
      if 16 ≤ bytes.length then
        let (state, rest) := runGroups table (bytes.length / 8) (~~~initial) bytes
        simpleUpdate (~~~state) (some (table 0)) rest
      else simpleUpdate initial (some (table 0)) bytes

private def referenceGroup (table : SlicingTable) (state : UInt32) (bytes : List UInt8) : UInt32 :=
  let word := (state ^^^ littleWord bytes).toNat
  table 0 (bytes[7]?.getD 0) ^^^ table 1 (bytes[6]?.getD 0) ^^^
    table 2 (bytes[5]?.getD 0) ^^^ table 3 (bytes[4]?.getD 0) ^^^
    table 4 (UInt8.ofNat (word / 16777216)) ^^^ table 5 (UInt8.ofNat (word / 65536)) ^^^
    table 6 (UInt8.ofNat (word / 256)) ^^^ table 7 (UInt8.ofNat word)

private theorem byteDigit (word : UInt32) (shift : UInt32) :
    (word >>> shift).toUInt8 = UInt8.ofNat (word.toNat / 2 ^ (shift.toNat % 32)) := by
  apply UInt8.toNat.inj
  simp [Nat.shiftRight_eq_div_pow]

private theorem groupStep_reference (table : SlicingTable) (state : UInt32) (bytes : List UInt8) :
    groupStep table state bytes = referenceGroup table state bytes := by
  simp [groupStep, referenceGroup, byteDigit]

private def exactGroups (table : SlicingTable) : Nat → UInt32 → List UInt8 → UInt32
  | 0, state, _ => state
  | count + 1, state, bytes =>
    exactGroups table count (referenceGroup table state bytes) (bytes.drop 8)

private theorem runGroups_exact (table : SlicingTable) (fuel : Nat)
    (state : UInt32) (bytes : List UInt8) (enough : (bytes.length - 1) / 8 ≤ fuel) :
    runGroups table fuel state bytes =
      (exactGroups table ((bytes.length - 1) / 8) state bytes,
        bytes.drop (8 * ((bytes.length - 1) / 8))) := by
  induction fuel generalizing state bytes with
  | zero =>
    have zeroGroups : (bytes.length - 1) / 8 = 0 := by omega
    simp [runGroups, exactGroups, zeroGroups]
  | succ fuel ih =>
    by_cases long : 8 < bytes.length
    · have groups : ((bytes.drop 8).length - 1) / 8 + 1 = (bytes.length - 1) / 8 := by
        simp only [List.length_drop]
        omega
      have sufficient : ((bytes.drop 8).length - 1) / 8 ≤ fuel := by omega
      simp only [runGroups, long, ite_true]
      rw [ih _ _ sufficient, ← groups, exactGroups, List.drop_drop, groupStep_reference]
      congr 1
      congr 1
      omega
    · have zeroGroups : (bytes.length - 1) / 8 = 0 := by omega
      simp [runGroups, long, exactGroups, zeroGroups]

theorem slicingUpdate_empty (initial : UInt32) (table : Option SlicingTable) :
    slicingUpdate initial table [] = some initial := rfl

theorem slicingUpdate_nil (initial : UInt32) (head : UInt8) (tail : List UInt8) :
    slicingUpdate initial none (head :: tail) = none := rfl

theorem slicingUpdate_short (initial : UInt32) (table : SlicingTable) (bytes : List UInt8)
    (short : bytes.length < 16) :
    slicingUpdate initial (some table) bytes = simpleUpdate initial (some (table 0)) bytes := by
  cases bytes with
  | nil => rfl
  | cons byte tail =>
    have small : ¬ 15 ≤ tail.length := by
      simp only [List.length_cons] at short
      omega
    simp [slicingUpdate, small]

/-- At or above the cutoff, the exact number of groups is floor((n-1)/8).
    The remaining bytes use row zero through the ordinary update. -/
theorem slicingUpdate_groups (initial : UInt32) (table : SlicingTable) (bytes : List UInt8)
    (long : 16 ≤ bytes.length) :
    slicingUpdate initial (some table) bytes =
      let count := (bytes.length - 1) / 8
      let state := exactGroups table count (~~~initial) bytes
      simpleUpdate (~~~state) (some (table 0)) (bytes.drop (8 * count)) := by
  have enough : (bytes.length - 1) / 8 ≤ bytes.length / 8 := by omega
  have nonempty : bytes.isEmpty = false := by
    cases bytes <;> simp_all
  simp [slicingUpdate, nonempty, long, runGroups_exact _ _ _ _ enough]

end GoLean.Hash.CRC32
