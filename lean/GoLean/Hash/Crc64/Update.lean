import GoLean.Hash.Crc64.Slicing

namespace GoLean.Hash.Crc64

private def index (word : BitVec 64) : Fin 256 :=
  let b := word.setWidth 8
  ⟨b.toNat, b.isLt⟩

private def byteStep (table : Table) (crc : BitVec 64) (byte : BitVec 8) : BitVec 64 :=
  table (index (crc ^^^ byte.zeroExtend 64)) ^^^ (crc >>> 8)

private def littleWord (bytes : List (BitVec 8)) : BitVec 64 :=
  bytes.foldr (fun b word => (word <<< 8) ||| b.zeroExtend 64) 0

private def sliceStep (helper : SlicingTable) (word : BitVec 64) : BitVec 64 :=
  (List.finRange 8).foldl (fun crc row =>
    crc ^^^ helper ⟨7-row.val, by omega⟩ (index (word >>> (8*row.val)))) 0

/-- Go keeps the final eight bytes for the byte loop. For execution, check
only whether a ninth byte exists instead of measuring the remaining list. -/
private def canSlice (bytes : List (BitVec 8)) : Bool :=
  decide (8 < bytes.length)

private def hasNinthByte (bytes : List (BitVec 8)) : Bool :=
  !(bytes.drop 8).isEmpty

@[csimp] private theorem canSlice_eq_hasNinthByte : @canSlice = @hasNinthByte := by
  funext bytes
  apply Bool.eq_iff_iff.mpr
  simp [canSlice, hasNinthByte, List.drop_eq_nil_iff]

private def runSlices (helper : SlicingTable) :
    Nat → BitVec 64 → List (BitVec 8) → BitVec 64 × List (BitVec 8)
  | 0, crc, bytes => (crc, bytes)
  | fuel+1, crc, bytes =>
    if canSlice bytes then
      runSlices helper fuel (sliceStep helper (crc ^^^ littleWord (bytes.take 8))) (bytes.drop 8)
    else (crc, bytes)

private def sameContents (left right : Table) : Bool :=
  (List.finRange 256).all fun i => left i == right i

private def chooseHelper (table : Table) (length : Nat) : Option SlicingTable :=
  if length < 64 then none
  else if sameContents table (makeTable ecma) then some buildSlicing8Tables.2
  else if sameContents table (makeTable iso) then some buildSlicing8Tables.1
  else if length ≥ 2048 then some (makeSlicingBy8Table table)
  else none

/-- Go 1.27.0 hash/crc64/crc64.go:141–178. The slicing loop always leaves
fewer than nine bytes, so the outer selection cannot repeat. -/
def update (crc : BitVec 64) (table : Table) (bytes : List (BitVec 8)) : BitVec 64 :=
  let (state, rest) := match chooseHelper table bytes.length with
    | none => (~~~crc, bytes)
    | some helper => runSlices helper (bytes.length / 8) (~~~crc) bytes
  ~~~(rest.foldl (byteStep table) state)

def publicUpdate (crc : BitVec 64) (table : Table) (bytes : List (BitVec 8)) :=
  update crc table bytes

def checksum (bytes : List (BitVec 8)) (table : Table) :=
  update 0 table bytes

def write (crc : BitVec 64) (table : Table) (bytes : List (BitVec 8)) :
    BitVec 64 × Nat × Bool :=
  (update crc table bytes, bytes.length, false)

theorem update_empty (crc : BitVec 64) (table : Table) :
    update crc table [] = crc := by
  simp [update, chooseHelper]

theorem update_one (crc : BitVec 64) (table : Table) (b : BitVec 8) :
    update crc table [b] = ~~~(byteStep table (~~~crc) b) := rfl

theorem publicUpdate_empty (crc : BitVec 64) (table : Table) :
    publicUpdate crc table [] = crc := update_empty crc table

theorem checksum_empty (table : Table) :
    checksum [] table = 0 := update_empty 0 table

theorem write_result (crc : BitVec 64) (table : Table) (bytes : List (BitVec 8)) :
    (write crc table bytes).2 = (bytes.length, false) := rfl


/-- Read the mixed word as eight base-256 digits, and apply the highest
slicing row to its least significant digit. -/
private def referenceSlice (helper : SlicingTable) (word : BitVec 64) : BitVec 64 :=
  (List.finRange 8).foldl (fun crc row =>
    crc ^^^ helper ⟨7 - row.val, by omega⟩
      (Fin.ofNat 256 (word.toNat / 256 ^ row.val))) 0

private theorem sliceStep_reference (helper : SlicingTable) (word : BitVec 64) :
    sliceStep helper word = referenceSlice helper word := by
  unfold sliceStep referenceSlice
  congr 1
  funext crc row
  have digit : index (word >>> (8 * row.val)) =
      Fin.ofNat 256 (word.toNat / 256 ^ row.val) := by
    apply Fin.ext
    simp [index, BitVec.toNat_setWidth, Nat.shiftRight_eq_div_pow, Nat.pow_mul]
  rw [digit]
/-- Advance through an exact number of complete eight-byte groups. The
number of groups is determined once from the original input length. -/
private def processGroups (helper : SlicingTable) :
    Nat → BitVec 64 → List (BitVec 8) → BitVec 64
  | 0, crc, _ => crc
  | groups + 1, crc, bytes =>
    processGroups helper groups (referenceSlice helper (crc ^^^ littleWord (bytes.take 8)))
      (bytes.drop 8)

private theorem runSlices_groups (helper : SlicingTable) (fuel : Nat)
    (crc : BitVec 64) (bytes : List (BitVec 8)) (enough : (bytes.length - 1) / 8 ≤ fuel) :
    runSlices helper fuel crc bytes =
      (processGroups helper ((bytes.length - 1) / 8) crc bytes,
        bytes.drop (8 * ((bytes.length - 1) / 8))) := by
  induction fuel generalizing crc bytes with
  | zero =>
    have zeroGroups : (bytes.length - 1) / 8 = 0 := by omega
    simp [runSlices, processGroups, zeroGroups]
  | succ fuel ih =>
    by_cases long : 8 < bytes.length
    · have groups : ((bytes.drop 8).length - 1) / 8 + 1 = (bytes.length - 1) / 8 := by
        simp only [List.length_drop]
        omega
      have sufficient : ((bytes.drop 8).length - 1) / 8 ≤ fuel := by omega
      simp only [runSlices, canSlice, long, decide_true, ite_true]
      rw [ih _ _ sufficient, ← groups, processGroups, List.drop_drop, sliceStep_reference]
      congr 1
      congr 1
      omega
    · have zeroGroups : (bytes.length - 1) / 8 = 0 := by omega
      simp [runSlices, canSlice, long, processGroups, zeroGroups]

/-- Independently characterizes the byte update through the low base-256
digit and the upper digits of the state. -/
private def referenceByte (table : Table) (crc : BitVec 64) (byte : BitVec 8) : BitVec 64 :=
  let column := (crc.toNat % 256) ^^^ byte.toNat
  table (Fin.ofNat 256 column) ^^^ BitVec.ofNat 64 (crc.toNat / 256)

private theorem byteStep_reference (table : Table) (crc : BitVec 64) (byte : BitVec 8) :
    byteStep table crc byte = referenceByte table crc byte := by
  unfold byteStep referenceByte index
  congr 1
  · apply congrArg table
    apply Fin.ext
    have bound : crc.toNat % 256 ^^^ byte.toNat < 256 := by
      simpa [BitVec.toNat_setWidth] using ((crc.setWidth 8) ^^^ byte).isLt
    simp [BitVec.toNat_setWidth, Nat.mod_eq_of_lt bound]
  · apply BitVec.eq_of_toNat_eq
    simp [Nat.shiftRight_eq_div_pow, Nat.mod_eq_of_lt (by omega : crc.toNat / 256 < 2^64)]

private theorem sameContents_iff (left right : Table) : sameContents left right = true ↔ left = right := by
  simp [sameContents, funext_iff]

private instance tableDecidableEq : DecidableEq Table := fun left right =>
  decidable_of_iff (sameContents left right = true) (sameContents_iff left right)

private def selectedGroups (table : Table) (length : Nat) : Option SlicingTable :=
  if 64 ≤ length ∧ table = makeTable ecma then some buildSlicing8Tables.2
  else if 64 ≤ length ∧ table = makeTable iso then some buildSlicing8Tables.1
  else if 2048 ≤ length then some (makeSlicingBy8Table table)
  else none

private theorem chooseHelper_spec (table : Table) (length : Nat) :
    chooseHelper table length = selectedGroups table length := by
  by_cases short : length < 64
  · simp [chooseHelper, selectedGroups, short, show ¬ 64 ≤ length by omega,
      show ¬ 2048 ≤ length by omega]
  · have enough : 64 ≤ length := Nat.le_of_not_gt short
    simp [chooseHelper, selectedGroups, short, enough, sameContents_iff]

/-- Exact source-shaped dispatch and final checksum for arbitrary model
tables. Slicing processes every eight-byte group that has a following byte,
and the remaining suffix uses the byte recurrence. -/
theorem update_spec (crc : BitVec 64) (table : Table) (bytes : List (BitVec 8)) :
    update crc table bytes =
      match selectedGroups table bytes.length with
      | none => ~~~(bytes.foldl (referenceByte table) (~~~crc))
      | some helper =>
        let count := (bytes.length - 1) / 8
        let state := processGroups helper count (~~~crc) bytes
        ~~~((bytes.drop (8 * count)).foldl (referenceByte table) state) := by
  rw [update, chooseHelper_spec]
  have stepEq : byteStep table = referenceByte table := funext fun state =>
    funext (byteStep_reference table state)
  cases selectedGroups table bytes.length with
  | none => simp [stepEq]
  | some helper =>
    have enough : (bytes.length - 1) / 8 ≤ bytes.length / 8 := by omega
    simp [runSlices_groups _ _ _ _ enough, stepEq]

theorem publicUpdate_spec (crc : BitVec 64) (table : Table) (bytes : List (BitVec 8)) :
    publicUpdate crc table bytes = update crc table bytes := rfl

theorem checksum_spec (bytes : List (BitVec 8)) (table : Table) :
    checksum bytes table = update 0 table bytes := rfl

theorem write_spec (crc : BitVec 64) (table : Table) (bytes : List (BitVec 8)) :
    write crc table bytes = (update crc table bytes, bytes.length, false) := rfl

end GoLean.Hash.Crc64
