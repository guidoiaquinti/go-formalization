import GoDiff.Math.Bits.Tuple
import GoLean.Html.Template.ContextAfterText

open GoLean.Html.Template
open GoLean.Html.Template.ContextMetadata
open GoLean.Html.Template.MarkupTransitions

def main : IO Unit := runTuple fun row => do
  let [fixture] := row | throw (IO.userError "expected fixture")
  let (c, input) : Context × String :=
    match fixture with
    | 0 => ({state := 8, delim := 1}, "abc?")
    | 1 => ({state := 8, delim := 1}, "abc?")
    | 2 => ({state := 8, delim := 1}, "abc?\"")
    | 3 => ({state := 7, delim := 2, element := 1, attr := 2}, "text/plain'")
    | 4 => ({state := 7, delim := 2, element := 1, attr := 2}, "text/javascript'")
    | 5 => ({state := 7, delim := 3}, "abc>")
    | 6 => ({state := 7, delim := 3}, "a=b>")
    | _ => ({state := 10, element := 1}, "</script>")
  let input := if fixture == 1 then "abc&#63;" else input
  let step (ctx : Context) (bs : List Nat) := if ctx.state == 8 then tURL ctx bs else tAttr ctx bs
  let walkAttribute (ctx : Context) (bs : List Nat) :=
    (step ctx (if fixture == 1 then [97, 98, 99, 63] else bs)).context
  match contextAfterText step walkAttribute c (input.toUTF8.data.toList.map UInt8.toNat) with
  | .error err => return err
  | .ok r =>
    return s!"{r.context.state.toNat} {r.context.element.toNat} {r.context.urlPart.toNat} {r.used}"
