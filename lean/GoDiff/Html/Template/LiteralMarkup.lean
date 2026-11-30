import GoLean.Html.Template.LiteralMarkup
import GoDiff.Math.Bits.Tuple

open GoLean.Html.Template.LiteralMarkup

private def table (i : Nat) : Replacement :=
  match i with
  | 0 => htmlTable false
  | 1 => htmlTable true
  | 2 => nospaceTable false
  | 3 => nospaceTable true
  | 4 => ⟨0,[]⟩
  | 5 => ⟨65534,[(65533,[114]),(65,[97,97])]⟩
  | 6 => ⟨66,[(32,[83]),(65,[84])]⟩
  | _ => ⟨1,[(0,[48])]⟩

def main : IO Unit := runTuple fun row => do
  let op :: kind :: style :: raw := row | throw (IO.userError "expected literal markup fixture")
  let data ← raw.mapM fun b => (·.toNat) <$> wordInput 8 b
  let value : Value := ⟨if style == 2 then data ++ [32,43] else data,if style < 2 then kind.toNat else 0⟩
  let result :=
    match op with
    | 0 => htmlReplacer data (table kind.toNat) (style%2 == 1)
    | 1 => stripTags data
    | 2 => htmlNospaceEscaper value
    | 3 => attrEscaper value
    | 4 => rcdataEscaper value
    | 5 => htmlEscaper value
    | _ => htmlNameFilter value
  return String.intercalate "," (result.map toString)
