import GoDiff.Math.Bits.Tuple
import GoLean.Html.Template.DefinedTemplates

def main : IO Unit := runTuple fun row => do
  let 0 :: fields := row | throw (IO.userError "missing row marker")
  let entries ← (fields.splitOn (-1)).mapM fun entry => do
    match entry with
    | [] => pure none
    | 0 :: _ => pure none
    | 1 :: name => pure (some (name.map Int.toNat))
    | _ => throw (IO.userError "invalid template slot")
  let out := GoLean.Html.Template.definedTemplates entries
  return String.intercalate "," (out.map toString)
