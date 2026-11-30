import GoDiff.Math.Bits.Tuple
import GoLean.Html.Template.EscapeBranch

open GoLean.Html.Template

def main : IO Unit := runTuple fun row => do
  let [mode] := row | throw (IO.userError "expected branch fixture")
  let start : Int := if mode == 4 then 10 else 0
  let body (c : Int) : Except String Int :=
    if mode == 3 then .error "missing"
    else .ok (if mode == 0 then 10 else if mode == 2 then 30 else if mode == 4 then 12 else c)
  let speculative (c : Int) : Except String Int :=
    .ok (if mode == 4 then 10 else if mode == 2 then 30 else c)
  let jump (c : Int) : Except String Int := .ok (if mode == 2 then start else c)
  let merge (a b : Except String Int) : Except String Int := do
    let a ← a
    let b ← b
    if a == b || b == 30 then return a else throw "branch"
  match escapeBranch (mode >= 2) start body Except.ok speculative jump jump merge
    (fun e => "reentry " ++ e) with
  | .ok c => return toString c
  | .error e => return e
