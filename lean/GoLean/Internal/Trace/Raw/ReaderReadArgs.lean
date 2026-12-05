import GoLean.Encoding.Binary.VarintRead

namespace GoLean.Internal.Trace.Raw

open GoLean.Encoding.Binary (ReaderError readUvarint)

/-- Go 1.27.0, src/internal/trace/raw/reader.go:84–94.
The count is the nonnegative part of Go's signed argument. -/
def readerReadArgs (onEnd : ReaderError) :
    Nat → List (BitVec 8) → Except ReaderError (List (BitVec 64)) × List (BitVec 8)
  | 0, bytes => (.ok [], bytes)
  | n + 1, bytes =>
    let arg := readUvarint bytes onEnd
    let remaining := bytes.drop arg.calls
    match arg.error with
    | some err => (.error err, remaining)
    | none =>
      let (tail, rest) := readerReadArgs onEnd n remaining
      (tail.map (arg.value :: ·), rest)

theorem readerReadArgs_zero (onEnd : ReaderError) (bytes : List (BitVec 8)) :
    readerReadArgs onEnd 0 bytes = (.ok [], bytes) := rfl

theorem readerReadArgs_firstError (onEnd err : ReaderError) (count : Nat)
    (bytes : List (BitVec 8)) (failed : (readUvarint bytes onEnd).error = some err) :
    readerReadArgs onEnd (count + 1) bytes =
      (.error err, bytes.drop (readUvarint bytes onEnd).calls) := by
  simp [readerReadArgs, failed]

end GoLean.Internal.Trace.Raw
