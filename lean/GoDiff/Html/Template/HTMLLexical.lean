import GoLean.Html.Template.HTMLLexical
import GoDiff.Math.Bits.Tuple

open GoLean.Html.Template.HTMLLexical

private def wire (bytes : List Nat) : String :=
  String.intercalate "," (bytes.map toString)

def main : IO Unit := runTuple fun row => do
  let byte :: off :: tagLength :: rest := row
    | throw (IO.userError "expected HTML lexical fixture")
  let raw := rest.map Int.toNat
  let tag := raw.take tagLength.toNat
  let data := raw.drop tagLength.toNat
  let b := byte.toNat
  let i := off.toNat
  let (index, element) := eatTagName data i
  let (attr, message) := eatAttrName data i
  return String.intercalate "|" [
    toString (asciiAlpha b), toString (asciiAlphaNum b), toString (isHTMLSpace b),
    toString (isHTMLSpaceOrASCIIAlnum b), toString (eatWhiteSpace data i),
    s!"{index}:{element}", s!"{attr}:{wire message}", toString (indexTagEnd data tag),
    toString (containsSpecialScriptTag data), wire (escapeSpecialScriptTags data), toString (attrType data)]
