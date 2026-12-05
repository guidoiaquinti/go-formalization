namespace GoLean.Fmt

/-- Go 1.27.0 fmt/scan.go:179–181. The input buffer is unchanged. -/
def ssRead (dst : List Nat) : Nat × String × List Nat :=
  (0, "ScanState's Read should not be called. Use ReadRune", dst)

/-- Go 1.27.0 fmt/scan.go:201–207 and 937. -/
def ssWidth (maximum : Int) : Int × Bool :=
  if maximum == 2^30 then (0, false) else (maximum, true)

/-- Go 1.27.0 fmt/scan.go:86–93. Returns the count, EOF flag, updated
destination and unconsumed source. -/
def stringReaderRead (src dst : List Nat) : Nat × Bool × List Nat × List Nat :=
  let n := min src.length dst.length
  (n, n == 0, src.take n ++ dst.drop n, src.drop n)

theorem ssRead_keeps_buffer (dst : List Nat) : (ssRead dst).2.2 = dst := rfl
theorem ssWidth_unset : ssWidth (2^30) = (0, false) := rfl
theorem stringReaderRead_empty_destination (src : List Nat) :
    stringReaderRead src [] = (0, true, [], src) := by
  simp [stringReaderRead]

end GoLean.Fmt
