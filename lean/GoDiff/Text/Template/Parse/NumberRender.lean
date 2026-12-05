import GoDiff.Math.Bits.Tuple
import GoLean.Text.Template.Parse.NumberRender

open GoLean.Text.Template.Parse

private def byteWire (bytes : List Nat) : String :=
  String.intercalate "," (bytes.map toString)

def main : IO Unit := runTuple fun row => do
  let present :: hasBuilder :: initialSize :: tail := row
    | throw (IO.userError "expected numeric text rendering properties")
  let initial := (tail.take initialSize.toNat).map Int.toNat
  let raw := (tail.drop initialSize.toNat).map Int.toNat
  let node := if present == 0 then none else some raw
  let rendered := (numberNodeString node).elim "panic" byteWire
  let (ok, final) := numberNodeWriteTo node (if hasBuilder == 0 then none else some initial)
  let written := (if ok then "ok:" else "panic:") ++ final.elim "nil" byteWire
  return rendered ++ "~" ++ written
