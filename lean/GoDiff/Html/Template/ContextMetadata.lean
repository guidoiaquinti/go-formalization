import GoLean.Html.Template.ContextMetadata
import GoLean.Strconv.QuoteRune
import GoDiff.Math.Bits.Tuple

open GoLean.Html.Template.ContextMetadata

private def changeContext (c : Context) (choice : Int) : Context :=
  match choice with
  | 1 => { c with state := c.state + 1 }
  | 2 => { c with delim := c.delim + 1 }
  | 3 => { c with urlPart := c.urlPart + 1 }
  | 4 => { c with jsCtx := c.jsCtx + 1 }
  | 5 => { c with attr := c.attr + 1 }
  | 6 => { c with element := c.element + 1 }
  | 7 => { c with braceDepth := some (c.braceDepth.getD [] ++ [17]) }
  | 8 => { c with errorIdentity := if c.errorIdentity.isNone then some 1 else none }
  | 9 =>
    if (c.braceDepth.getD []).isEmpty then
      { c with braceDepth := if c.braceDepth.isNone then some [] else none }
    else c
  | 10 => { c with nodeIdentity := some 1 }
  | 11 => { c with errorIdentity := c.errorIdentity.map fun _ => 3 }
  | _ => c

private def encode (bytes : List Nat) : String :=
  "x" ++ String.ofList (bytes.flatMap fun byte =>
    (GoLean.Strconv.QuoteRune.hexDigits 2 byte).map Char.ofNat)

def main : IO Unit := runTuple fun row => do
  let state :: delim :: url :: js :: attr :: element :: hasError :: hasDepth :: mutation ::
      depthLength :: data := row | throw (IO.userError "expected context metadata and template name")
  let ctx : Context := {
    state := ← wordInput 8 state, delim := ← wordInput 8 delim, urlPart := ← wordInput 8 url
    jsCtx := ← wordInput 8 js, attr := ← wordInput 8 attr, element := ← wordInput 8 element
    braceDepth := if hasDepth == 0 then none else some (data.take depthLength.toNat)
    errorIdentity := if hasError == 0 then none else some hasError.toNat
    errorText := "html/template: fixture<&"
  }
  let name ← (data.drop depthLength.toNat).mapM fun byte => (·.toNat) <$> wordInput 8 byte
  let display := encode ((contextString ctx).toUTF8.data.toList.map UInt8.toNat)
  let cloned := contextClone ctx
  return String.intercalate " " [stateString ctx.state, delimString ctx.delim, urlPartString ctx.urlPart,
    attrString ctx.attr, elementString ctx.element, display,
    toString (contextEq ctx (changeContext ctx mutation)), encode (contextMangle ctx name),
    toString (contextEq ctx cloned.value), toString cloned.value.braceDepth.isSome,
    toString cloned.independentDepthCells, toString (isComment ctx.state),
    toString (isInTag ctx.state), toString (isInScriptLiteral ctx.state)]
