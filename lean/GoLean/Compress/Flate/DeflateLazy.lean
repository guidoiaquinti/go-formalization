namespace GoLean.Compress.Flate

/-- Scalar state after an early return from lazy deflation. The supported domain is
unsynchronized lookahead below 262 bytes, or synchronized empty lookahead with
no pending literal or tokens.
https://github.com/golang/go/blob/go1.27.0/src/compress/flate/deflate.go#L477-L511 -/
def deflateLazy (index windowEnd maxInsertIndex : Int) (sync : Bool) : Int × Int :=
  if windowEnd - index < 4 + 258 && !sync then
    (index, maxInsertIndex)
  else
    (index, windowEnd - (4 - 1))

theorem deflateLazy_wait (index windowEnd insert : Int)
    (short : windowEnd - index < 262) :
    deflateLazy index windowEnd insert false = (index, insert) := by
  simp [deflateLazy, short]

theorem deflateLazy_syncEmpty (index insert : Int) :
    deflateLazy index index insert true = (index, index - 3) := by
  simp [deflateLazy]

end GoLean.Compress.Flate
