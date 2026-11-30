import GoLean.Math.RandV2.ChaChaStream
import GoLean.Encoding.Binary.EndianRead
import GoLean.Strings.CutPrefix

namespace GoLean.Math.RandV2

open GoLean.Encoding.Binary

inductive ChaChaUnmarshalStatus where
  | ok | bufferError | stateError | boundsPanic

private def readHeader : List (BitVec 8) := [114,101,97,100,98,117,102,58]
private def stateHeader : List (BitVec 8) := [99,104,97,99,104,97,56,58]

private def advance (state : ChaChaStream) : Nat → ChaChaStream
  | 0 => state
  | n+1 => advance (chaCha8Uint64 state).2 n

private def restoreState (old : ChaChaStream) (data : List (BitVec 8)) :
    ChaChaUnmarshalStatus × ChaChaStream :=
  if data.length != 48 || data.take 8 != stateHeader then (.stateError, old)
  else
    let used := (bigUint64 (data.drop 8)).getD 0
    if used > 124 then (.stateError, old)
    else
      let seed := [16, 24, 32, 40].map fun offset =>
        BitVec.ofNat 64 ((littleUint64 (data.drop offset)).getD 0)
      let state := advance (newChaCha8 seed) used
      (.ok, {state with pending := old.pending})

/-- The optional read buffer is committed before the core state is decoded. -/
def chaCha8UnmarshalBinary (old : ChaChaStream) (data : List (BitVec 8)) :
    ChaChaUnmarshalStatus × ChaChaStream :=
  let (rest, found) := GoLean.Strings.cutPrefix data readHeader
  if !found then restoreState old rest
  else
    match rest with
    | [] => (.bufferError, old)
    | head :: tail =>
      let size := head.toNat
      if size = 255 then (.boundsPanic, old)
      else if tail.length < size then (.bufferError, old)
      else if size > 8 then (.boundsPanic, old)
      else restoreState {old with pending := tail.take size} (tail.drop size)

theorem chaCha8UnmarshalBinary_empty (old : ChaChaStream) :
    chaCha8UnmarshalBinary old [] = (.stateError, old) := rfl

theorem chaCha8UnmarshalBinary_bufferCommitted (old : ChaChaStream) :
    chaCha8UnmarshalBinary old (readHeader ++ [1, 42]) =
      (.stateError, {old with pending := [42]}) := rfl

theorem chaCha8UnmarshalBinary_missingBufferLength (old : ChaChaStream) :
    chaCha8UnmarshalBinary old readHeader = (.bufferError, old) := rfl

end GoLean.Math.RandV2
