namespace GoLean.Internal.Trace.Raw

-- Go 1.27.0, src/internal/trace/raw/textwriter.go:21–27.
-- The callback models a single write, returning its count and error status.
def newTextWriter (v : UInt32) (write : String → Nat × Bool) : Option UInt32 × Bool :=
  let (_, failed) := write ("Trace Go1." ++ toString v ++ "\n")
  if failed then (none, true) else (some v, false)

theorem newTextWriter_spec (v : UInt32) (write : String → Nat × Bool) :
    newTextWriter v write =
      let failed := (write ("Trace Go1." ++ toString v ++ "\n")).2
      (if failed then none else some v, failed) := by
  simp only [newTextWriter]
  split <;> simp_all

end GoLean.Internal.Trace.Raw
