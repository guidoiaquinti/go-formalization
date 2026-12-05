namespace GoLean.Archive.Tar

/-- A view describes the range of an existing block, with no transfer of storage. -/
structure BlockView where
  start : Nat
  length : Nat

/-- Go 1.27.0 archive/tar/format.go:169–173. Each view spans the same block. -/
def blockToV7 (_ : List Nat) : BlockView := ⟨0, 512⟩
def blockToGNU (_ : List Nat) : BlockView := ⟨0, 512⟩
def blockToSTAR (_ : List Nat) : BlockView := ⟨0, 512⟩
def blockToUSTAR (_ : List Nat) : BlockView := ⟨0, 512⟩
def blockToSparse (_ : List Nat) : BlockView := ⟨0, 512⟩

/-- Go 1.27.0 archive/tar/format.go:249–251. -/
def blockReset (_ : List Nat) : List Nat := List.replicate 512 0

/-- Go 1.27.0 archive/tar/strconv.go:55–60. -/
def parseString (bytes : List Nat) : List Nat := bytes.takeWhile (· != 0)

structure StringField where
  bytes : List Nat
  errorState : Nat

/-- Go 1.27.0 archive/tar/strconv.go:63–80 for nonempty destinations.
Error state 1 denotes ErrFieldTooLong. Other previous errors are preserved. -/
def formatStringField (dest source : List Nat) (prior : Nat) : StringField :=
  let width := dest.length
  let copied := source.take width ++ dest.drop source.length
  if source.length < width then
    ⟨copied.set source.length 0, prior⟩
  else if source.length > width then
    if copied[width - 1]? == some 47 then
      let leading := source.take (width - 1)
      let n := ((leading.reverse.dropWhile (· == 47)).length)
      ⟨copied.set n 0, 1⟩
    else ⟨copied, 1⟩
  else ⟨copied, prior⟩

theorem blockToV7_full (bytes : List Nat) : blockToV7 bytes = ⟨0, 512⟩ := rfl
theorem blockToGNU_full (bytes : List Nat) : blockToGNU bytes = ⟨0, 512⟩ := rfl
theorem blockToSTAR_full (bytes : List Nat) : blockToSTAR bytes = ⟨0, 512⟩ := rfl
theorem blockToUSTAR_full (bytes : List Nat) : blockToUSTAR bytes = ⟨0, 512⟩ := rfl
theorem blockToSparse_full (bytes : List Nat) : blockToSparse bytes = ⟨0, 512⟩ := rfl

theorem blockReset_zeros (bytes : List Nat) : blockReset bytes = List.replicate 512 0 := rfl
theorem parseString_zero (bytes : List Nat) : parseString (0 :: bytes) = [] := rfl

theorem formatStringField_short (dest source : List Nat) (prior : Nat)
    (short : source.length < dest.length) :
    formatStringField dest source prior =
      ⟨(source.take dest.length ++ dest.drop source.length).set source.length 0, prior⟩ := by
  simp [formatStringField, short]

end GoLean.Archive.Tar
