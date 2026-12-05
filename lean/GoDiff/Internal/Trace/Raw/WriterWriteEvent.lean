import GoDiff.Math.Bits.Tuple
import GoLean.Internal.Trace.Raw.WriterWriteEvent

open GoLean.Internal.Trace.Raw

private def render (bytes : List (BitVec 8)) : String :=
  String.intercalate "," (bytes.map (toString ∘ BitVec.toNat))

def main : IO Unit := runTuple fun row => do
  let sameVersion :: fixed :: stack :: hasData :: event :: failure :: argCount :: terms := row
    | throw (IO.userError "expected event profile and data")
  let args ← (terms.take argCount.toNat).mapM (wordInput 64)
  let data := (terms.drop argCount.toNat).map (BitVec.ofNat 8 ∘ Int.toNat)
  let (code, writes, buffer) := writerWriteEvent (sameVersion != 0) fixed.toNat (stack != 0) (hasData != 0)
    (BitVec.ofNat 8 event.toNat) (args.map BitVec.toNat) data [254] failure.toNat
  return s!"{code}|{render buffer}|{writes.length}|{String.intercalate ";" (writes.map render)}"
