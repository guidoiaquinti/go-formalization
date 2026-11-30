import GoDiff.Math.Bits.Tuple
import GoLean.Encoding.Json.EncoderInit

open GoLean.Encoding.Json

private def render (result : Except String FreshEncoder) : String :=
  match result with
  | .error msg => msg
  | .ok e =>
    let body := String.intercalate "," (e.indent.map toString)
    s!"{e.writer} {e.offset} {e.depth} {e.capacity} {e.multiline} {e.colonSpace} {e.commaSpace}|{body}"

def main (args : List String) : IO Unit := runTuple fun row => do
  if args == ["state-reset"] then
    let [writer, supplied, multi] := row | throw (IO.userError "missing internal reset metadata")
    let available := if writer == 2 then some 28 else none
    return render (.ok (resetEncoderState writer.toNat supplied.toNat available
      (multi != 0) none none none))
  if args == ["reset"] then
    let [valid, oldAlias, within, writer, multi] := row
      | throw (IO.userError "missing reset metadata")
    let id := if writer == 0 then none else some writer.toNat
    let available := if writer == 2 then some 28 else none
    return render (resetTextEncoder (valid != 0) (oldAlias != 0) (within != 0) 32 id
      available (multi != 0) none none none)
  let [writer, multi, colon, comma, indent] := row | throw (IO.userError "missing encoder metadata")
  let id := if writer == 0 then none else some writer.toNat
  let option := fun n : Int => if n == 0 then none else some (n == 2)
  let indent := if indent == 0 then none else some [32, 32]
  return render (newTextEncoder id (if writer == 2 then 28 else 0) (multi != 0)
    (option colon) (option comma) indent)
