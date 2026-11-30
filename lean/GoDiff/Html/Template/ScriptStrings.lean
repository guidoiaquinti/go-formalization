import GoLean.Html.Template.ScriptStrings
import GoDiff.Math.Bits.Tuple

open GoLean.Html.Template.ScriptStrings
open GoLean.Html.Template.LiteralMarkup (Replacement Value)

private def table (kind : Nat) : Replacement :=
  if kind < 4 then scriptTable kind
  else if kind == 4 then ⟨0,[]⟩
  else ⟨8234,[(0,[88]),(65,[90]),(8232,[76]),(8233,[])]⟩

def main : IO Unit := runTuple fun row => do
  let op :: kind :: style :: raw := row | throw (IO.userError "expected JavaScript string fixture")
  let data ← raw.mapM fun b => (·.toNat) <$> wordInput 8 b
  let v : Value := ⟨if style == 2 then data ++ [32,43] else data,if style < 2 then kind.toNat else 0⟩
  let out := match op with
    | 0 => replace data (table kind.toNat)
    | 1 => jsStrEscaper v
    | 2 => jsTmplLitEscaper v
    | _ => jsRegexpEscaper v
  return String.intercalate "," (out.map toString)
