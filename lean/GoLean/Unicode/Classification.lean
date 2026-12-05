import GoLean.Encoding.Json.IsLetterOrDigit
import GoLean.Unicode.ClassificationTables

namespace GoLean.Unicode.Classification

private def between (r lo hi : Int) : Bool := lo ≤ r && r ≤ hi

private def inRanges (r : Nat) (ranges : List (Nat × Nat × Nat)) : Bool :=
  ranges.any fun (lo, hi, stride) => lo ≤ r && r ≤ hi && (r - lo) % stride == 0

/-- The selected code point lies on a stride of a pinned category range. -/
def CategoryMember (r : Nat) (ranges : List (Nat × Nat × Nat)) : Prop :=
  ∃ lo hi stride, (lo, hi, stride) ∈ ranges ∧
    lo ≤ r ∧ r ≤ hi ∧ (r - lo) % stride = 0

private theorem inRanges_iff (r : Nat) (ranges : List (Nat × Nat × Nat)) :
    inRanges r ranges = true ↔ CategoryMember r ranges := by
  rw [inRanges, List.any_eq_true]
  constructor
  · rintro ⟨⟨lo, hi, stride⟩, member, rangeTest⟩
    exact ⟨lo, hi, stride, member, by simpa [and_assoc] using rangeTest⟩
  · rintro ⟨lo, hi, stride, member, rangeTest⟩
    exact ⟨(lo, hi, stride), member, by simpa [and_assoc] using rangeTest⟩

private def latinUpper (r : Int) : Bool :=
  between r 0x41 0x5a || between r 0xc0 0xd6 || between r 0xd8 0xde

private def latinLower (r : Int) : Bool :=
  between r 0x61 0x7a || r == 0xb5 || between r 0xdf 0xf6 || between r 0xf8 0xff

private def latinLetter (r : Int) : Bool :=
  latinUpper r || latinLower r || r == 0xaa || r == 0xba

/-- Go 1.27.0 unicode/digit.go:8–13 and unicode/letter.go:170–179.
Only ASCII digits are accepted within the signed Latin-1 branch. -/
def isDigit (r : Int) : Bool :=
  if r ≤ 0xff then between r 0x30 0x39
  else if r ≤ 0x10ffff then inRanges r.toNat digitRanges else false

/-- Go 1.27.0 unicode/graphic.go:90–95. The Latin-1 mask is expressed
as ranges; the remaining entries reuse the pinned Unicode Letter table. -/
def isLetter (r : Int) : Bool :=
  if 0 ≤ r && r ≤ 0xff then latinLetter r
  else if 0x100 ≤ r && r ≤ 0x10ffff then GoLean.Encoding.Json.isTagLetter r.toNat
  else false

/-- Go 1.27.0 unicode/letter.go:184–190. -/
def isUpper (r : Int) : Bool :=
  if 0 ≤ r && r ≤ 0xff then latinUpper r
  else if 0x100 ≤ r && r ≤ 0x10ffff then inRanges r.toNat upperRanges
  else false

/-- Go 1.27.0 unicode/letter.go:193–199. -/
def isLower (r : Int) : Bool :=
  if 0 ≤ r && r ≤ 0xff then latinLower r
  else if 0x100 ≤ r && r ≤ 0x10ffff then inRanges r.toNat lowerRanges
  else false

theorem isDigit_latin (r : Int) (latin : r ≤ 0xff) :
    isDigit r = true ↔ 0x30 ≤ r ∧ r ≤ 0x39 := by
  simp [isDigit, latin, between]

theorem isDigit_outside (r : Int) (outside : r < 0 ∨ 0x10ffff < r) :
    isDigit r = false := by
  rcases outside with h | h
  · simp [isDigit, between, show r ≤ 0xff by omega, show ¬ (0x30 ≤ r) by omega]
  · simp [isDigit, show ¬ (r ≤ 0xff) by omega, show ¬ (r ≤ 0x10ffff) by omega]

theorem isLetter_latin (r : Int) (nonnegative : 0 ≤ r) (latin : r ≤ 0xff) :
    isLetter r = (isUpper r || isLower r || r == 0xaa || r == 0xba) := by
  simp [isLetter, isUpper, isLower, latinLetter, nonnegative, latin]

theorem isLetter_outside (r : Int) (outside : r < 0 ∨ 0x10ffff < r) :
    isLetter r = false := by
  rcases outside with h | h <;> simp [isLetter, show ¬ (0 ≤ r ∧ r ≤ 0xff) by omega,
    show ¬ (0x100 ≤ r ∧ r ≤ 0x10ffff) by omega]

theorem isUpper_outside (r : Int) (outside : r < 0 ∨ 0x10ffff < r) :
    isUpper r = false := by
  rcases outside with h | h <;> simp [isUpper, show ¬ (0 ≤ r ∧ r ≤ 0xff) by omega,
    show ¬ (0x100 ≤ r ∧ r ≤ 0x10ffff) by omega]

theorem isLower_outside (r : Int) (outside : r < 0 ∨ 0x10ffff < r) :
    isLower r = false := by
  rcases outside with h | h <;> simp [isLower, show ¬ (0 ≤ r ∧ r ≤ 0xff) by omega,
    show ¬ (0x100 ≤ r ∧ r ≤ 0x10ffff) by omega]

set_option maxRecDepth 8192 in

theorem isDigit_categories :
    isDigit 0xb2 = false ∧ isDigit 0x660 = true ∧ isDigit 0x104a0 = true := by decide +kernel

set_option maxRecDepth 8192 in

theorem isLetter_categories :
    isLetter 0x5f = false ∧ isLetter 0xaa = true ∧ isLetter 0x1c5 = true ∧
    isLetter 0xd800 = false ∧ isLetter 0x10400 = true := by decide +kernel

set_option maxRecDepth 8192 in

theorem isUpper_categories :
    isUpper 0xc0 = true ∧ isUpper 0x1c5 = false ∧ isUpper 0x10400 = true := by decide +kernel

set_option maxRecDepth 8192 in

theorem isLower_categories :
    isLower 0xb5 = true ∧ isLower 0xaa = false ∧ isLower 0x1c5 = false ∧
    isLower 0x10428 = true := by decide +kernel

/-- Go 1.27.0 unicode/letter.go:202–207. -/
def isTitle (r : Int) : Bool :=
  if 0x100 ≤ r && r ≤ 0x10ffff then inRanges r.toNat titleRanges else false

theorem isDigit_spec (r : Int) :
    isDigit r = true ↔ (0x30 ≤ r ∧ r ≤ 0x39) ∨
      (0x100 ≤ r ∧ r ≤ 0x10ffff ∧ CategoryMember r.toNat digitRanges) := by
  by_cases latin : r ≤ 0xff
  · simp [isDigit, latin, between, show ¬ (0x100 ≤ r) by omega]
  · simp [isDigit, latin, inRanges_iff, show ¬ (r ≤ 0x39) by omega,
      show 0x100 ≤ r by omega]

theorem isUpper_spec (r : Int) :
    isUpper r = true ↔ (0x41 ≤ r ∧ r ≤ 0x5a) ∨ (0xc0 ≤ r ∧ r ≤ 0xd6) ∨
      (0xd8 ≤ r ∧ r ≤ 0xde) ∨
      (0x100 ≤ r ∧ r ≤ 0x10ffff ∧ CategoryMember r.toNat upperRanges) := by
  by_cases latin : 0 ≤ r ∧ r ≤ 0xff
  · simp [isUpper, latin, latinUpper, between, show ¬ (0x100 ≤ r) by omega, or_assoc]
  · have a : ¬ (0x41 ≤ r ∧ r ≤ 0x5a) := by omega
    have b : ¬ (0xc0 ≤ r ∧ r ≤ 0xd6) := by omega
    have c : ¬ (0xd8 ≤ r ∧ r ≤ 0xde) := by omega
    simp [isUpper, latin, inRanges_iff, a, b, c, and_assoc]

theorem isLower_spec (r : Int) :
    isLower r = true ↔ (0x61 ≤ r ∧ r ≤ 0x7a) ∨ r = 0xb5 ∨
      (0xdf ≤ r ∧ r ≤ 0xf6) ∨ (0xf8 ≤ r ∧ r ≤ 0xff) ∨
      (0x100 ≤ r ∧ r ≤ 0x10ffff ∧ CategoryMember r.toNat lowerRanges) := by
  by_cases latin : 0 ≤ r ∧ r ≤ 0xff
  · simp [isLower, latin, latinLower, between, show ¬ (0x100 ≤ r) by omega, or_assoc]
  · have a : ¬ (0x61 ≤ r ∧ r ≤ 0x7a) := by omega
    have b : r ≠ 0xb5 := by omega
    have c : ¬ (0xdf ≤ r ∧ r ≤ 0xf6) := by omega
    have d : ¬ (0xf8 ≤ r ∧ r ≤ 0xff) := by omega
    simp [isLower, latin, inRanges_iff, a, b, c, d, and_assoc]

theorem isLetter_spec (r : Int) :
    isLetter r = true ↔
      (0 ≤ r ∧ r ≤ 0xff ∧ (isUpper r = true ∨ isLower r = true ∨ r = 0xaa ∨ r = 0xba)) ∨
      (0x100 ≤ r ∧ r ≤ 0x10ffff ∧ GoLean.Encoding.Json.InLetterRanges r.toNat) := by
  by_cases latin : 0 ≤ r ∧ r ≤ 0xff
  · simp [isLetter, latin, isUpper, isLower, latinLetter,
      show ¬ (0x100 ≤ r) by omega, or_assoc]
  · have notLatin : ¬ (0 ≤ r ∧ r ≤ 0xff ∧
        (isUpper r = true ∨ isLower r = true ∨ r = 0xaa ∨ r = 0xba)) :=
      fun h => latin ⟨h.1, h.2.1⟩
    rw [or_iff_right notLatin]
    simp [isLetter, latin, GoLean.Encoding.Json.isTagLetter_spec, and_assoc]

theorem isTitle_spec (r : Int) :
    isTitle r = true ↔ 0x100 ≤ r ∧ r ≤ 0x10ffff ∧ CategoryMember r.toNat titleRanges := by
  simp [isTitle, inRanges_iff, and_assoc]

theorem isTitle_outside (r : Int) (outside : r < 0x100 ∨ 0x10ffff < r) :
    isTitle r = false := by
  rcases outside with h | h <;> simp [isTitle, show ¬ (0x100 ≤ r ∧ r ≤ 0x10ffff) by omega]

theorem isTitle_categories :
    isTitle 0x1c4 = false ∧ isTitle 0x1c5 = true ∧ isTitle 0x1c6 = false ∧
    isTitle 0x1f88 = true ∧ isTitle 0x1f90 = false := by decide +kernel

/-- The C0 and C1 control blocks are the complete category Cc. -/
def isControl (r : Int) : Bool := between r 0 0x1f || between r 0x7f 0x9f

theorem isControl_spec (r : Int) :
    isControl r = true ↔ (0 ≤ r ∧ r ≤ 0x1f) ∨ (0x7f ≤ r ∧ r ≤ 0x9f) := by
  simp [isControl, between]

/-- Unicode White_Space, including the source's Latin-1 special cases. -/
def isSpace (r : Int) : Bool :=
  if r ≤ 0xff then between r 9 13 || r == 0x20 || r == 0x85 || r == 0xa0
  else between r 0x2000 0x200a || between r 0x2028 0x2029 ||
    r == 0x1680 || r == 0x202f || r == 0x205f || r == 0x3000

theorem isSpace_latin (r : Int) (latin : r ≤ 0xff) :
    isSpace r = true ↔ (9 ≤ r ∧ r ≤ 13) ∨ r = 0x20 ∨ r = 0x85 ∨ r = 0xa0 := by
  simp [isSpace, latin, between, or_assoc]

theorem isSpace_nonLatin (r : Int) (nonLatin : 0xff < r) :
    isSpace r = true ↔ (0x2000 ≤ r ∧ r ≤ 0x200a) ∨ (0x2028 ≤ r ∧ r ≤ 0x2029) ∨
      r = 0x1680 ∨ r = 0x202f ∨ r = 0x205f ∨ r = 0x3000 := by
  simp [isSpace, show ¬ (r ≤ 0xff) by omega, between, or_assoc]

private def category (r : Int) (ranges : List (Nat × Nat × Nat)) : Bool :=
  if 0 ≤ r && r ≤ 0x10ffff then inRanges r.toNat ranges else false

def isMark (r : Int) : Bool := category r markRanges
def isNumber (r : Int) : Bool := category r numberRanges
def isPunct (r : Int) : Bool := category r punctRanges
def isSymbol (r : Int) : Bool := category r symbolRanges

private theorem category_iff (r : Int) (ranges : List (Nat × Nat × Nat)) :
    category r ranges = true ↔ 0 ≤ r ∧ r ≤ 0x10ffff ∧ CategoryMember r.toNat ranges := by
  simp [category, inRanges_iff, and_assoc]

theorem isMark_spec (r : Int) :
    isMark r = true ↔ 0 ≤ r ∧ r ≤ 0x10ffff ∧ CategoryMember r.toNat markRanges :=
  category_iff r markRanges

theorem isNumber_spec (r : Int) :
    isNumber r = true ↔ 0 ≤ r ∧ r ≤ 0x10ffff ∧ CategoryMember r.toNat numberRanges :=
  category_iff r numberRanges

theorem isPunct_spec (r : Int) :
    isPunct r = true ↔ 0 ≤ r ∧ r ≤ 0x10ffff ∧ CategoryMember r.toNat punctRanges :=
  category_iff r punctRanges

theorem isSymbol_spec (r : Int) :
    isSymbol r = true ↔ 0 ≤ r ∧ r ≤ 0x10ffff ∧ CategoryMember r.toNat symbolRanges :=
  category_iff r symbolRanges

private theorem category_outside (r : Int) (ranges : List (Nat × Nat × Nat))
    (h : r < 0 ∨ 0x10ffff < r) : category r ranges = false := by
  rcases h with h | h <;> simp [category, show ¬ (0 ≤ r ∧ r ≤ 0x10ffff) by omega]

theorem isMark_outside (r : Int) (h : r < 0 ∨ 0x10ffff < r) :
    isMark r = false := category_outside r markRanges h

theorem isNumber_outside (r : Int) (h : r < 0 ∨ 0x10ffff < r) :
    isNumber r = false := category_outside r numberRanges h

theorem isPunct_outside (r : Int) (h : r < 0 ∨ 0x10ffff < r) :
    isPunct r = false := category_outside r punctRanges h

theorem isSymbol_outside (r : Int) (h : r < 0 ∨ 0x10ffff < r) :
    isSymbol r = false := category_outside r symbolRanges h

set_option maxRecDepth 8192 in
theorem isMark_examples :
    isMark 0xb4 = false ∧ isMark 0x301 = true ∧ isMark 0xfe0f = true := by decide +kernel

set_option maxRecDepth 8192 in
theorem isNumber_examples :
    isNumber 0xb2 = true ∧ isNumber 0x2160 = true ∧ isNumber 0x41 = false := by decide +kernel

set_option maxRecDepth 8192 in
theorem isPunct_examples :
    isPunct 0x5f = true ∧ isPunct 0x3001 = true ∧ isPunct 0x2b = false := by decide +kernel

set_option maxRecDepth 8192 in
theorem isSymbol_examples :
    isSymbol 0x24 = true ∧ isSymbol 0x1f600 = true ∧ isSymbol 0x21 = false := by decide +kernel

private def spaceSeparator (r : Int) : Bool :=
  r == 0x20 || r == 0xa0 || r == 0x1680 || between r 0x2000 0x200a ||
    r == 0x202f || r == 0x205f || r == 0x3000

def isPrint (r : Int) : Bool :=
  isLetter r || isMark r || isNumber r || isPunct r || isSymbol r || r == 0x20

def isGraphic (r : Int) : Bool :=
  isPrint r || spaceSeparator r

theorem isPrint_categories (r : Int) :
    isPrint r = true ↔ isLetter r = true ∨ isMark r = true ∨ isNumber r = true ∨
      isPunct r = true ∨ isSymbol r = true ∨ r = 0x20 := by
  simp [isPrint, or_assoc]

theorem isGraphic_categories (r : Int) :
    isGraphic r = true ↔ isPrint r = true ∨ r = 0x20 ∨ r = 0xa0 ∨ r = 0x1680 ∨
      (0x2000 ≤ r ∧ r ≤ 0x200a) ∨ r = 0x202f ∨ r = 0x205f ∨ r = 0x3000 := by
  simp [isGraphic, spaceSeparator, between, or_assoc]

end GoLean.Unicode.Classification
