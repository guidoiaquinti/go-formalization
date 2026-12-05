import GoLean.Encoding.Binary.VarintAppend

namespace GoLean.Internal.Trace.Raw

open GoLean.Encoding.Binary (uvarintBytes)

-- Go 1.27.0, src/internal/trace/raw/event.go:64–76.
-- The caller supplies the HasData flag resolved by the version's event table.
def eventEncodedSize (hasData : Bool) (args : List Nat) (dataLength : Nat) : Nat :=
  1 + (args.map fun arg => (uvarintBytes arg).length).sum +
    (if hasData then (uvarintBytes dataLength).length + dataLength else 0)

theorem eventEncodedSize_wireLength (hasData : Bool) (args : List Nat)
    (data : List (BitVec 8)) (eventType : BitVec 8) :
    eventEncodedSize hasData args data.length =
      ([eventType] ++ args.flatMap uvarintBytes ++
        (if hasData then uvarintBytes data.length ++ data else [])).length := by
  cases hasData <;> simp [eventEncodedSize] <;> omega

end GoLean.Internal.Trace.Raw
