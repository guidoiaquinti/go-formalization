import GoDiff.Math.Bits.Tuple
import GoLean.Html.Template.MakeEscaper

open GoLean.Html.Template

def main : IO Unit := runTuple fun row => do
  let [ns] := row | throw (IO.userError "expected namespace identity")
  let e := makeEscaper (if ns < 0 then none else some ns.toNat)
  let field := fun xs : Option (List Nat) =>
    match xs with
    | none => "nil"
    | some xs => toString xs.length
  return String.intercalate " " (
    (e.nameSpace.map toString).getD "nil" ::
    ([e.output, e.derived, e.called, e.actionEdits, e.templateEdits, e.textEdits].map field) ++
    [(e.rangeContext.map toString).getD "nil"])
