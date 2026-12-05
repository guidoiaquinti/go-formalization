import GoLean.Hash.Crc64.Table

namespace GoLean.Hash.Crc64

private def advance (table : Table) (crc : BitVec 64) : BitVec 64 :=
  let index := crc.setWidth 8
  table ⟨index.toNat, index.isLt⟩ ^^^ (crc >>> 8)

abbrev SlicingTable := Fin 8 → Table

private def entry (table : Table) (index : Fin 256) : Nat → BitVec 64
  | 0 => table index
  | row+1 => advance table (entry table index row)

/-- Go 1.27.0 hash/crc64/crc64.go:74–85. The first row copies the source
table, and each later row advances the checksum by one zero byte. -/
def makeSlicingBy8Table (table : Table) : SlicingTable :=
  fun row index => entry table index row.val

/-- Go 1.27.0 hash/crc64/crc64.go:39–42. Project the two global assignments. -/
def buildSlicing8Tables : SlicingTable × SlicingTable :=
  (makeSlicingBy8Table (makeTable iso), makeSlicingBy8Table (makeTable ecma))

/-- Materialize the two predefined tables once in the executable. The
kernel model still uses the row recurrence for each table lookup. -/
private def slicingRows (table : SlicingTable) : Vector (Vector (BitVec 64) 256) 8 :=
  Vector.ofFn fun row => Vector.ofFn (table row)

private def cachedIso := slicingRows (makeSlicingBy8Table (makeTable iso))
private def cachedEcma := slicingRows (makeSlicingBy8Table (makeTable ecma))

private def cachedSlicing8Tables : SlicingTable × SlicingTable :=
  (fun row col => cachedIso[row.val][col.val],
   fun row col => cachedEcma[row.val][col.val])

@[csimp] private theorem buildSlicing8Tables_cached :
    buildSlicing8Tables = cachedSlicing8Tables := by
  apply Prod.ext
  · funext row column
    simp [buildSlicing8Tables, cachedSlicing8Tables, cachedIso, slicingRows]
  · funext row column
    simp [buildSlicing8Tables, cachedSlicing8Tables, cachedEcma, slicingRows]

theorem makeSlicingBy8Table_first (table : Table) :
    makeSlicingBy8Table table 0 = table := rfl

theorem makeSlicingBy8Table_advance (table : Table) (row : Fin 8) (index : Fin 256)
    (next : row.val + 1 < 8) :
    makeSlicingBy8Table table ⟨row.val+1, next⟩ index =
      advance table (makeSlicingBy8Table table row index) := rfl

theorem buildSlicing8Tables_first :
    buildSlicing8Tables.1 0 = makeTable iso ∧
    buildSlicing8Tables.2 0 = makeTable ecma := ⟨rfl, rfl⟩

/-- Advance by zero bytes using the low base-256 digit as an index and
retaining the upper digits of the previous row. -/
private def zeroByteRemainder (table : Table) : Nat → Nat → Nat
  | 0, value => value
  | count + 1, value =>
    let previous := zeroByteRemainder table count value
    let index : Fin 256 := ⟨previous % 256, Nat.mod_lt _ (by decide)⟩
    (table index).toNat ^^^ (previous / 256)

private theorem entry_remainder (table : Table) (index : Fin 256) (row : Nat) :
    (entry table index row).toNat = zeroByteRemainder table row (table index).toNat := by
  induction row with
  | zero => rfl
  | succ row ih =>
    simp [entry, advance, zeroByteRemainder, BitVec.toNat_setWidth,
      Nat.shiftRight_eq_div_pow, ih]

theorem makeSlicingBy8Table_remainder (table : Table) (row : Fin 8) (index : Fin 256) :
    (makeSlicingBy8Table table row index).toNat =
      zeroByteRemainder table row.val (table index).toNat :=
  entry_remainder table index row.val

/-- Both installed tables satisfy the row equation at every index. -/
theorem buildSlicing8Tables_remainder (row : Fin 8) (index : Fin 256) :
    ((buildSlicing8Tables.1 row index).toNat, (buildSlicing8Tables.2 row index).toNat) =
      (zeroByteRemainder (makeTable iso) row.val (makeTable iso index).toNat,
       zeroByteRemainder (makeTable ecma) row.val (makeTable ecma index).toNat) := by
  simp [buildSlicing8Tables, makeSlicingBy8Table_remainder]

end GoLean.Hash.Crc64
