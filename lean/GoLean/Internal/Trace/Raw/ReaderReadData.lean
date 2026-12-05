import GoLean.Encoding.Binary.VarintRead

namespace GoLean.Internal.Trace.Raw

open GoLean.Encoding.Binary (ReaderError readUvarint)

/-- Go 1.27.0, src/internal/trace/raw/reader.go:96–110. The payload loop
uses the signed machine-width conversion of the decoded length. -/
def readerReadData (width : Nat) (onEnd : ReaderError) (bytes : List (BitVec 8)) :
    Except ReaderError (List (BitVec 8)) × List (BitVec 8) :=
  let size := readUvarint bytes onEnd
  let payload := bytes.drop size.calls
  match size.error with
  | some err => (.error err, payload)
  | none =>
    let count := (BitVec.ofNat width size.value.toNat).toInt.toNat
    if count ≤ payload.length then (.ok (payload.take count), payload.drop count)
    else (.error onEnd, [])

theorem readerReadData_prefixError (width : Nat) (onEnd err : ReaderError)
    (bytes : List (BitVec 8)) (failed : (readUvarint bytes onEnd).error = some err) :
    readerReadData width onEnd bytes =
      (.error err, bytes.drop (readUvarint bytes onEnd).calls) := by
  simp [readerReadData, failed]

theorem readerReadData_zero (onEnd : ReaderError) (bytes : List (BitVec 8)) :
    readerReadData 64 onEnd (0 :: bytes) = (.ok [], bytes) := by
  change (if 0 ≤ bytes.length then (Except.ok (bytes.take 0), bytes.drop 0) else
    (Except.error onEnd, [])) = (Except.ok [], bytes)
  simp

end GoLean.Internal.Trace.Raw
