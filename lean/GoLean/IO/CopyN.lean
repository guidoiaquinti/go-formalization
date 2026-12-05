namespace GoLean.IO

inductive CopyFailure where
  | eof | read | write | shortWrite
  deriving DecidableEq

/-- Go 1.27.0 io/io.go:363–372, after Copy writes through a LimitedReader.
The delegated result carries the count and any copy error. -/
def copyN (limit written : Int) (failure : Option CopyFailure) : Int × Option CopyFailure :=
  if written = limit then (limit, none)
  else if written < limit && failure.isNone then (written, some .eof)
  else (written, failure)

theorem copyN_complete (limit : Int) (failure : Option CopyFailure) :
    copyN limit limit failure = (limit, none) := by
  simp [copyN]

theorem copyN_earlyEOF (limit written : Int) (short : written < limit) :
    copyN limit written none = (written, some .eof) := by
  simp [copyN, Int.ne_of_lt short, short]

theorem copyN_preservesFailure (limit written : Int) (failure : CopyFailure)
    (different : written ≠ limit) :
    copyN limit written (some failure) = (written, some failure) := by
  simp [copyN, different]

end GoLean.IO
