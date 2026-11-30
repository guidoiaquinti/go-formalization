import GoLean.Sort.SearchInterval
import GoLean.Strconv.PinnedPrintTables

namespace GoLean.Strconv.PrintClassification

/-- Go 1.27.0 strconv/quote.go:493–507. The reused interval search uses
the same midpoint on nonnegative Go slice bounds. -/
def bsearch (values : Array Nat) (target : Nat) : Nat × Bool :=
  let index := GoLean.Sort.searchInterval (fun i => target ≤ values[i]!) 0 values.size
  (index, index < values.size && values[index]! == target)

private def inRanges (values : Array Nat) (target : Nat) : Bool :=
  let index := (bsearch values target).1
  index < values.size && values[index - index % 2]! ≤ target && target ≤ values[index + (1 - index % 2)]!

/-- Go 1.27.0 strconv/quote.go:518–559 and the pinned isprint.go tables. -/
def isPrint (rune : Int) : Bool :=
  if rune ≤ 0xff then
    (0x20 ≤ rune && rune ≤ 0x7e) || (0xa1 ≤ rune && rune != 0xad)
  else
    let value := rune.toNat
    if value < 0x10000 then
      inRanges PrintTables.isPrint16 value && !(bsearch PrintTables.isNotPrint16 value).2
    else
      inRanges PrintTables.isPrint32 value &&
        (value ≥ 0x20000 || !(bsearch PrintTables.isNotPrint32 (value - 0x10000)).2)

/-- Go 1.27.0 strconv/quote.go:574–581. A negative rune is narrowed
to its unsigned low 16 bits after passing the signed upper-bound check. -/
def isInGraphicList (rune : Int) : Bool :=
  rune ≤ 0xffff && (bsearch PrintTables.isGraphic ((rune % 65536).toNat)).2

/-- Go 1.27.0 strconv/quote.go:564–569. -/
def isGraphic (rune : Int) : Bool :=
  isPrint rune || isInGraphicList rune

theorem bsearch_first (values : Array Nat) (target cut : Nat) (bounded : cut ≤ values.size)
    (partition : ∀ i < values.size, target ≤ values[i]! ↔ cut ≤ i) :
    bsearch values target = (cut, decide (cut < values.size) && values[cut]! == target) := by
  have result := GoLean.Sort.searchInterval_partition
    (fun i => decide (target ≤ values[i]!)) 0 values.size cut (Nat.zero_le _) bounded
    (fun i _ upper => by simpa using partition i upper)
  simp [bsearch, result]

theorem isPrint_negative (rune : Int) (negative : rune < 0) : isPrint rune = false := by
  have latin : rune ≤ 0xff := by omega
  have low : ¬ (0x20 ≤ rune) := by omega
  have spaces : ¬ (0xa1 ≤ rune) := by omega
  simp [isPrint, latin, low, spaces]

theorem isPrint_softHyphen : isPrint 0xad = false := by decide

theorem isInGraphicList_alias (negative : Int) (valid : negative < 0) :
    isInGraphicList negative = isInGraphicList (negative % 65536) := by
  have leftBound : negative ≤ 0xffff := by omega
  have rightBound : negative % 65536 ≤ 0xffff := by omega
  simp [isInGraphicList, leftBound, rightBound]

theorem isGraphic_negativeAlias (negative : Int) (valid : negative < 0) :
    isGraphic negative = isInGraphicList (negative % 65536) := by
  simp [isGraphic, isPrint_negative negative valid, isInGraphicList_alias negative valid]

theorem isGraphic_negativeWitness : isGraphic (-65376) = true := by
  rw [isGraphic_negativeAlias (-65376) (by decide)]
  change isInGraphicList 160 = true
  simp +decide [isInGraphicList, bsearch, PrintTables.isGraphic, GoLean.Sort.searchInterval]

end GoLean.Strconv.PrintClassification
