import GoDiff.Math.Bits.Tuple
import GoLean.Internal.Trace.Traceviewer.ViewOptions

open GoLean.Internal.Trace.Traceviewer

private def render (bytes : List Nat) : String := String.intercalate "," (bytes.map toString)

def main : IO Unit := runTuple fun row => do
  let index :: start :: stop :: count :: payload := row | throw (IO.userError "expected URL and option profile")
  let view := (payload.take count.toNat).map Int.toNat
  let flags := (payload.drop count.toNat).map Int.toNat
  let ranges := [(start, stop), (stop, start)]
  return s!"{render (rangeUrl view start stop)}|{(viewUrl view ranges index |>.map render).getD "-"}|{requestUtilFlags flags}"
