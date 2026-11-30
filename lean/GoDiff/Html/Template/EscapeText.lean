import GoDiff.Math.Bits.Tuple
import GoLean.Html.Template.EscapeText

open GoLean.Html.Template
open GoLean.Html.Template.ContextMetadata

def main : IO Unit := runTuple fun row => do
  let [fixture] := row | throw (IO.userError "expected fixture")
  let (start, input, steps) : BitVec 8 × String × List (BitVec 8 × Nat) :=
    match fixture with
    | 0 => (0, "a < b", [(0, 5)])
    | 1 => (0, "<!DOCTYPE html>", [(0, 15)])
    | 2 => (0, "A<!--hidden-->B", [(5, 5), (0, 9), (0, 1)])
    | 3 => (25, "x*/", [(19, 3)])
    | 4 => (15, "x\n*/", [(10, 4)])
    | _ => (25, "unfinished", [(25, 10)])
  match escapeText {state := start} (input.toUTF8.data.toList.map UInt8.toNat)
      (steps.map fun (state, used) => ({state}, used)) with
  | .error err => return err
  | .ok (c, edit) =>
    let result := (edit.map fun bs => String.ofList (bs.map Char.ofNat)).getD "-"
    return s!"{c.state.toNat}|{(result.replace "\n" "<LF>")}"
