import Init.Data.UInt.Lemmas

namespace GoLean.Hash.CRC32

abbrev Table := UInt8 → UInt32

private def reflected (poly word : UInt32) : Nat → UInt32
  | 0 => word
  | n + 1 =>
    let shifted := word >>> 1
    let next := if word &&& 1 == 1 then shifted ^^^ poly else shifted
    reflected poly next n

/-- Go 1.27.0, src/hash/crc32/crc32_generic.go:20–40.
The byte-indexed function represents all 256 entries of the fresh table. -/
def simpleMakeTable (poly : UInt32) : Table :=
  fun i => reflected poly i.toUInt32 8

/-- Reflected polynomial division in natural-number arithmetic. -/
def reflectedRemainder (poly : Nat) : Nat → Nat → Nat
  | 0, value => value
  | rounds + 1, value =>
    reflectedRemainder poly rounds
      (if value % 2 = 1 then (value / 2) ^^^ poly else value / 2)

private theorem reflected_remainder (poly word : UInt32) (rounds : Nat) :
    (reflected poly word rounds).toNat = reflectedRemainder poly.toNat rounds word.toNat := by
  induction rounds generalizing word with
  | zero => rfl
  | succ rounds ih =>
    rw [reflected, ih, reflectedRemainder]
    have low : (word &&& 1) = 1 ↔ word.toNat % 2 = 1 := by
      rw [← UInt32.toNat_inj]
      simp
    simp only [beq_iff_eq, low]
    split <;> simp [Nat.shiftRight_eq_div_pow, *]

theorem simpleMakeTable_remainder (poly : UInt32) (index : UInt8) :
    (simpleMakeTable poly index).toNat = reflectedRemainder poly.toNat 8 index.toNat := by
  simp [simpleMakeTable, reflected_remainder]

inductive TableKind where
  | ieee
  | castagnoli
  | fresh
  deriving DecidableEq

/-- Go 1.27.0, src/hash/crc32/crc32.go:122–133.
The tags distinguish the two shared tables from a fresh generic allocation. -/
def makeTable (poly : UInt32) : TableKind × Table :=
  let kind := if poly == 0xedb88320 then TableKind.ieee
    else if poly == 0x82f63b78 then TableKind.castagnoli else TableKind.fresh
  (kind, simpleMakeTable poly)

private def tableStep (tab : Table) (word : UInt32) (byte : UInt8) : UInt32 :=
  tab (word.toUInt8 ^^^ byte) ^^^ (word >>> 8)

/-- Go 1.27.0, src/hash/crc32/crc32_generic.go:44–50.
A nil table is unused on empty input and causes panic on the first byte. -/
def simpleUpdate (word : UInt32) (table : Option Table) (bytes : List UInt8) : Option UInt32 :=
  match table, bytes with
  | _, [] => some word
  | none, _ :: _ => none
  | some tab, _ :: _ => some (~~~(bytes.foldl (tableStep tab) (~~~word)))

theorem simpleMakeTable_topBit (poly : UInt32) :
    simpleMakeTable poly 128 = poly := by
  have shifts : (128 : UInt32) >>> 1 >>> 1 >>> 1 >>> 1 >>> 1 >>> 1 >>> 1 >>> 1 = 0 := by decide
  simp (config := { decide := true }) [simpleMakeTable, reflected, shifts]

theorem simpleMakeTable_zeroEntry (poly : UInt32) :
    simpleMakeTable poly 0 = 0 := by
  simp (config := { decide := true }) [simpleMakeTable, reflected]

theorem makeTable_ieee : (makeTable 0xedb88320).1 = .ieee := rfl
theorem makeTable_castagnoli : (makeTable 0x82f63b78).1 = .castagnoli := rfl

theorem makeTable_custom (poly : UInt32)
    (otherIEEE : poly ≠ 0xedb88320) (otherCastagnoli : poly ≠ 0x82f63b78) :
    (makeTable poly).1 = .fresh := by
  simp [makeTable, otherIEEE, otherCastagnoli]

theorem simpleUpdate_empty (word : UInt32) (table : Option Table) :
    simpleUpdate word table [] = some word := by
  cases table <;> rfl

theorem simpleUpdate_missingTable (word : UInt32) (head : UInt8) (tail : List UInt8) :
    simpleUpdate word none (head :: tail) = none := rfl

theorem simpleUpdate_single (word : UInt32) (table : Table) (byte : UInt8) :
    simpleUpdate word (some table) [byte] =
      some (~~~(table ((~~~word).toUInt8 ^^^ byte) ^^^ ((~~~word) >>> 8))) := rfl

theorem simpleUpdate_append (word : UInt32) (table : Table) (left right : List UInt8) :
    simpleUpdate word (some table) (left ++ right) =
      (simpleUpdate word (some table) left).bind fun mid => simpleUpdate mid (some table) right := by
  cases left <;> cases right <;> simp [simpleUpdate, List.foldl_append]

end GoLean.Hash.CRC32
