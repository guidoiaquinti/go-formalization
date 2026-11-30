import GoDiff.Math.Bits.Tuple
import GoLean.Html.Template.EscapeAction

open GoLean.Html.Template

def main : IO Unit := runTuple fun row => do
  let [state, delim, part, mode] := row | throw (IO.userError "expected action fixture")
  let commands := if mode == 2 then ["html"] else if mode == 3 then ["html", "print"] else [""]
  let c : ContextMetadata.Context :=
    { state := BitVec.ofInt 8 state
      delim := BitVec.ofInt 8 delim
      urlPart := BitVec.ofInt 8 part }
  match escapeAction c (mode == 1) commands true with
  | .error e => return e
  | .ok (c, edits) =>
    return s!"{c.state.toNat} {c.delim.toNat} {c.jsCtx.toNat}|{(edits.map (String.intercalate ",")).getD "-"}"
