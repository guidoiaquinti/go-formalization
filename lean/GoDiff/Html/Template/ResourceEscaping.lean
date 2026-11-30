import GoLean.Html.Template.ResourceEscaping
import GoDiff.Math.Bits.Tuple

open GoLean.Html.Template.ResourceEscaping
open GoLean.Html.Template.LiteralMarkup (Value)

private def render (bytes : List Nat) : String := String.intercalate "," (bytes.map toString)

def main : IO Unit := runTuple fun row => do
  let op :: kind :: style :: left :: right :: raw := row |
    throw (IO.userError "expected resource escaping fixture")
  let data ← raw.mapM fun b => (·.toNat) <$> wordInput 8 b
  let value : Value := ⟨if style == 2 then data ++ [32,43] else data,if style < 2 then kind.toNat else 0⟩
  match op with
  | 0 =>
    let builder := if style == 0 then none else some [67,0]
    return ((filterSrcsetElement data left right builder).map render).getD "panic"
  | 1 => return render (srcsetFilterAndEscaper value)
  | 2 => return render (cssEscaper value)
  | _ => return render (cssValueFilter value)
