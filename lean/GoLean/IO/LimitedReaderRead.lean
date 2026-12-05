namespace GoLean.IO

/-- Go 1.27.0 io/io.go:472–482. The result records the delegated request
length, returned count and error, and the remaining limit. A missing
request indicates that no read was invoked. -/
def limitedReaderRead (remaining : Int) (bufferLength : Nat)
    (read : Nat → Nat × Option α) (eof : α) : Option Nat × Nat × Option α × Int :=
  if remaining ≤ 0 then (none, 0, some eof, remaining)
  else
    let requested := min bufferLength remaining.toNat
    let (n, err) := read requested
    (some requested, n, err, remaining - n)

theorem limitedReaderRead_exhausted (remaining : Int) (bufferLength : Nat)
    (read : Nat → Nat × Option α) (eof : α) (exhausted : remaining ≤ 0) :
    limitedReaderRead remaining bufferLength read eof = (none, 0, some eof, remaining) := by
  simp [limitedReaderRead, exhausted]

theorem limitedReaderRead_forwards (remaining : Int) (bufferLength : Nat)
    (read : Nat → Nat × Option α) (eof : α) (positive : 0 < remaining) :
    limitedReaderRead remaining bufferLength read eof =
      let requested := min bufferLength remaining.toNat
      let (n, err) := read requested
      (some requested, n, err, remaining - n) := by
  simp [limitedReaderRead, Int.not_le.mpr positive]

end GoLean.IO
