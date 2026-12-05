import GoLean.Go.Types.ObjectID

namespace GoLean.Go.Doc

private def collapsedSpace (b : Nat) : Bool :=
  b == 32 || b == 13 || b == 9

private def scanClean (previousSpace : Bool) : List Nat → List Nat
  | [] => []
  | b :: rest =>
    let space := collapsedSpace b
    if space && previousSpace then scanClean true rest
    else (if space then 32 else b) :: scanClean space rest

private def trimLastSpace : List Nat → List Nat
  | [] => []
  | [b] => if b == 32 then [] else [b]
  | b :: c :: rest => b :: trimLastSpace (c :: rest)

/-- Go 1.27.0 go/doc/reader.go:495–516. Initialize the previous byte to
space, normalize CR and TAB during the scan, then remove a final space. -/
def clean (bytes : List Nat) : List Nat := trimLastSpace (scanClean true bytes)

private def compact (previousSpace : Bool) : List Nat → List Nat
  | [] => []
  | b :: rest =>
    if collapsedSpace b then
      let tail := compact true rest
      if previousSpace || tail.isEmpty then tail else 32 :: tail
    else b :: compact false rest

private theorem scanClean_space_first (bytes : List Nat) :
    scanClean true bytes = [] ∨ ∃ b rest, scanClean true bytes = b :: rest ∧ b ≠ 32 := by
  induction bytes with
  | nil => exact Or.inl rfl
  | cons b rest ih =>
    cases h : collapsedSpace b with
    | false =>
      right
      exact ⟨b, scanClean false rest, by simp [scanClean, h], by
        intro hb
        subst b
        contradiction⟩
    | true => simpa [scanClean, h] using ih

private theorem trimLastSpace_cons (b : Nat) (rest : List Nat) (h : b ≠ 32) :
    trimLastSpace (b :: rest) = b :: trimLastSpace rest := by
  cases rest <;> simp [trimLastSpace, h]

private theorem compact_scan (bytes : List Nat) (previous : Bool) :
    trimLastSpace (scanClean previous bytes) = compact previous bytes := by
  induction bytes generalizing previous with
  | nil => rfl
  | cons b rest ih =>
    cases h : collapsedSpace b with
    | false =>
      have nonspace : b ≠ 32 := by
        intro hb
        subst b
        contradiction
      simp [scanClean, compact, h, ih, trimLastSpace_cons b _ nonspace]
    | true =>
      cases previous with
      | true => simp [scanClean, compact, h, ih]
      | false =>
        have same := ih true
        rcases scanClean_space_first rest with empty | ⟨first, tail, firstNonspace, different⟩
        · simp [empty, trimLastSpace] at same
          simp [scanClean, compact, h, empty, trimLastSpace, same]
        · rw [firstNonspace, trimLastSpace_cons first tail different] at same
          simp [scanClean, compact, h, firstNonspace, trimLastSpace, ← same,
            trimLastSpace_cons first tail different]

/-- Whitespace runs are handled by the delayed specification: a separator
is emitted only if a nonblank byte has already been seen and another follows. -/
theorem clean_spec (bytes : List Nat) :
    clean bytes = compact true bytes := compact_scan bytes true

/-- Go 1.27.0 go/doc/reader.go:397–400 and 933–956. Compare names as
raw bytes to preserve the Go map lookup's handling of invalid UTF-8. -/
def readerPredeclaredTypes : List String :=
  ["any", "bool", "byte", "comparable", "complex64", "complex128", "error",
    "float32", "float64", "int", "int8", "int16", "int32", "int64", "rune",
    "string", "uint", "uint8", "uint16", "uint32", "uint64", "uintptr"]

def predeclaredNameBytes : List (List Nat) :=
  readerPredeclaredTypes.map fun name => name.toUTF8.data.toList.map UInt8.toNat

def readerIsPredeclared (name : List Nat) (hasLocalType : Bool) : Bool :=
  predeclaredNameBytes.contains name && !hasLocalType

theorem readerIsPredeclared_spec (name : List Nat) (hasLocalType : Bool) :
    readerIsPredeclared name hasLocalType = true ↔
      name ∈ predeclaredNameBytes ∧ hasLocalType = false := by
  simp [readerIsPredeclared]

/-- Go 1.27.0 go/doc/reader.go:201–203. The low bit represents
AllDecls, and the first-rune export predicate reuses ObjectID. -/
def readerIsVisible (mode : Int) (name : List Nat) : Bool :=
  (mode % 2 == 1) || GoLean.Go.Types.ObjectID.isExported name

theorem readerIsVisible_spec (mode : Int) (name : List Nat) :
    readerIsVisible mode name = true ↔
      mode % 2 = 1 ∨ GoLean.Go.Types.ObjectID.isExported name = true := by
  simp [readerIsVisible]

end GoLean.Go.Doc
