import GoDiff.Math.Bits.Tuple
import GoLean.Html.Template.Join

open GoLean.Html.Template
open GoLean.Html.Template.ContextMetadata

def main : IO Unit := runTuple fun row => do
  let [as, au, aj, ad, bs, bu, bj, bd] := row
    | throw (IO.userError "expected two contexts")
  let ctx (s u j d : Int) : Context :=
    {state := BitVec.ofInt 8 s, urlPart := BitVec.ofInt 8 u, jsCtx := BitVec.ofInt 8 j,
      delim := BitVec.ofInt 8 d}
  match join (ctx as au aj ad) (ctx bs bu bj bd) with
  | .error .branch => return "branch"
  | .error .bounds => return "bounds"
  | .ok c => return s!"{c.state.toNat} {c.urlPart.toNat} {c.jsCtx.toNat} {c.delim.toNat}"
