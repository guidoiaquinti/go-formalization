import GoDiff.Math.Bits.Tuple
import GoLean.Cmd.Link.Internal.Ld.OutBufText

open GoLean.Cmd.Link.Internal.Ld.OutBufWords (newOutBuf seekSet offset)
open GoLean.Cmd.Link.Internal.Ld.OutBufText

private def bytes (data : List Nat) : String :=
  "[" ++ String.intercalate "," (data.map toString) ++ "]"

def main : IO Unit := runTuple fun row => do
  let start :: first :: second :: third :: fourth :: width :: padded :: length :: paddingLength :: rest := row
    | throw (IO.userError "expected output buffer text trace")
  let initial := (rest.take start.toNat).map Int.toNat
  let rest := rest.drop start.toNat
  let text := (rest.take length.toNat).map Int.toNat
  let pad := ((rest.drop length.toNat).take paddingLength.toNat).map Int.toNat
  let initial := (write (newOutBuf true) initial).1
  let (out, len) := write (seekSet initial first) text
  let firstPos := offset out
  let out := writeString (seekSet out second) text
  let secondPos := offset out
  let (panicN, out) := writeStringN (seekSet out third) text width
  let thirdPos := offset out
  let (panicPad, out) := writeStringPad (seekSet out fourth) text padded pad
  let d := data out
  let afterAlias := d.set 0 91
  return s!"{len}|{firstPos},{secondPos},{thirdPos},{offset out}|{if panicN then 1 else 0},{if panicPad then 1 else 0}|{bytes d}|{bytes afterAlias}"
