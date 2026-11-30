import GoDiff.Math.Bits.Tuple
import GoLean.Html.Template.Funcs

open GoLean.Html.Template

private def entry (profile : Int) (name : String) : FuncEntry :=
  ⟨name, 2, profile != 1, if profile == 2 then none else some
    (if profile == 3 then 0 else if profile == 4 || profile == 5 then 2
     else if profile == 6 then 3 else 1), profile == 5⟩

def main : IO Unit := runTuple fun row => do
  let [profile, order] := row | throw (IO.userError "expected profile and iteration order")
  let old := [("f", 1)]
  let entries := if order == 0 then [entry profile "f"]
    else if order == 1 then [entry 0 "f", entry profile "g"]
    else [entry profile "g", entry 0 "f"]
  let (exec, parsed, error) := templateFuncs old old entries
  let code := match error with
    | none => 0
    | some .name => 1
    | some .value => 2
    | some .resultCount => 3
    | some .secondResult => 4
  return s!"{code} {(exec.lookup "f").getD 0} {(parsed.lookup "g").getD 0}"
