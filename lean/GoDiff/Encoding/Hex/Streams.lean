import GoDiff.Math.Bits.Tuple
import GoLean.Encoding.Hex.Streams

open GoLean.Encoding.Hex

private def bytes (value : List Nat) : String :=
  String.intercalate "," (value.map toString)

def main : IO Unit := runTuple fun row => do
  match row with
  | [0, identity] =>
    let heap : EncoderHeap := {objects := [⟨identity.toNat, 0, [165]⟩], calls := []}
    let (slot, next) := newEncoder identity.toNat heap
    let current := next.objects[slot]!
    let prior := next.objects[0]!
    return s!"{current.delegate}|{current.error}|{current.buffer.length}|{current.buffer.all (· == 0)}|{slot != 0}|{prior.buffer == [165]}|{next.calls.isEmpty}"
  | [1, identity] =>
    let (first, next, calls, delegate, error, pending, buffer) := allocateDecoder 0 identity.toNat
    let (second, _, moreCalls, _) := allocateDecoder next identity.toNat
    return s!"{delegate}|{error}|{pending.isNone}|{buffer.length}|{buffer.all (· == 0)}|{first != second}|{calls + moreCalls}"
  | 2 :: sticky :: mode :: errorAt :: err :: raw =>
    let result := encoderWrite ⟨mode.toNat, errorAt.toNat, err.toNat⟩ sticky.toNat
      (raw.map Int.toNat)
    return s!"{result.count}|{result.error}|{String.intercalate ";" (result.writes.map bytes)}"
  | 3 :: sticky :: err :: len :: pendingLen :: raw =>
    let payload := raw.map Int.toNat
    let result := decoderRead (payload.take pendingLen.toNat) (payload.drop pendingLen.toNat)
      (List.replicate len.toNat 125) sticky.toNat err.toNat
    return s!"{result.count}|{result.error}|{bytes result.output}|{bytes result.pending}|{result.sticky}|{result.readSize}"
  | _ => throw (IO.userError "expected stream operation and operands")
