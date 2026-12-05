import GoDiff.Math.Bits.Tuple
import GoLean.Encoding.Gob.EncoderState

open GoLean.Encoding.Gob

private def hex (data : List Nat) : String :=
  let digit (n : Nat) := Char.ofNat (if n < 10 then 48+n else 87+n)
  String.ofList (data.flatMap fun b => [digit (b / 16),digit (b % 16)])

def main : IO Unit := runTuple fun row => do
  let [root, left, right, firstErr, secondErr, order, start, field, delta] := row |
    throw (IO.userError "incomplete encoder state profile")
  let e1 := newEncoder root.toNat
  let e2 := encoderPushWriter e1 left.toNat
  let e3 := encoderPushWriter e2 right.toNat
  let e4 := encoderPopWriter e3
  let e5 := encoderPopWriter e4
  let writers := [e1,e2,e3,e4,e5].map (fun e => (encoderWriter e).getD 0)
  let err := encoderSetError (encoderSetError (encoderSetError e5 firstErr.toNat) 0) secondErr.toNat
  let (id1,pool1) := encoderNewEncoderState e1.pool
  let (id2,pool2) := encoderNewEncoderState pool1
  let (release1,release2) := if order == 0 then (id1,id2) else (id2,id1)
  let (reuse1,pool3) := encoderNewEncoderState
    (encoderFreeEncoderState (encoderFreeEncoderState pool2 release1) release2)
  let (reuse2,_) := encoderNewEncoderState pool3
  let (bytes,old) := encoderStateUpdate [9] start none
  let (bytes,old) := encoderStateUpdate bytes old (some field)
  let (bytes,old) := encoderStateUpdate bytes old (some (field+delta))
  return s!"{String.intercalate "," (writers.map toString)}|{err.latchedError}|{reuse1},{reuse2}|{old}:{hex bytes}"
