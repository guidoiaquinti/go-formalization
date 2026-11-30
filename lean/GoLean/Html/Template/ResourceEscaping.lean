import GoLean.Html.Template.LiteralMarkup
import GoLean.Html.Template.URLProcessing
import GoLean.Strings.ReplaceAll

namespace GoLean.Html.Template.ResourceEscaping

open LiteralMarkup (Bytes Value)
open HTMLLexical (isHTMLSpace isHTMLSpaceOrASCIIAlnum)

private def ascii (s : String) : Bytes := s.toUTF8.data.toList.map UInt8.toNat

private def unsafeImage : Bytes := ascii "#ZgotmplZ"

private def normalizeURL (s : Bytes) : Bytes :=
  (URLProcessing.processURLOnto s true (some [])).map Prod.fst |>.getD s

/-- Go 1.27.0 html/template/url.go:185. Keeps HTML whitespace around a
valid normalized URL and requires all metadata bytes to be spaces or ASCII
alphanumeric. None represents an invalid slice or builder panic. -/
def filterSrcsetElement (input : Bytes) (left right : Int) (builder : Option Bytes) :
    Option Bytes := do
  let out ← builder
  if left < 0 || right < left || left > Int.ofNat input.length then none
  else
    let count := (right-left).toNat
    let item := (input.drop left.toNat).take count
    let lead := item.takeWhile isHTMLSpace
    let trimmed := item.drop lead.length
    let address := trimmed.takeWhile (!isHTMLSpace ·)
    let metadata := trimmed.drop address.length
    let truncated := item.length < count
    if truncated && metadata.isEmpty then none
    else if !URLProcessing.isSafeURL address || !metadata.all isHTMLSpaceOrASCIIAlnum then
      some (out ++ unsafeImage)
    else if truncated then none
    else some (out ++ lead ++ normalizeURL address ++ metadata)

/-- Go 1.27.0 html/template/url.go:143. Preserves trusted srcset, and
treats a trusted URL as a single candidate even when it contains commas. -/
def srcsetFilterAndEscaper (value : Value) : Bytes :=
  if value.kind == 7 then value.data
  else if value.kind == 6 then GoLean.Strings.replaceAll (normalizeURL value.data) [44] [37,50,99]
  else
    let elements := value.data.splitOn 44
    List.intercalate [44] (elements.map fun item =>
      (filterSrcsetElement item 0 (Int.ofNat item.length) (some [])).getD [])

private def cssSpecial : Bytes := [0,9,10,12,13,34,38,39,40,41,43,47,58,59,60,62,92,123,125]

private def cssEscapeBytes : Nat → Bytes → Bytes
  | 0, input => input
  | _+1, [] => []
  | n+1, input =>
    let (r,width) := GoLean.Unicode.Utf8.decodeRuneInString input
    let rest := input.drop width
    let suffix := cssEscapeBytes n rest
    if r == 92 then [92,92] ++ suffix
    else if cssSpecial.contains r then
      let digits := (GoLean.Strconv.integerFormatUint (BitVec.ofNat 64 r) 16).getD []
      let spacer := rest.isEmpty || CSSLexical.isHex (rest.headD 0) ||
        CSSLexical.isCSSSpace (rest.headD 0)
      [92] ++ digits ++ (if spacer then [32] else []) ++ suffix
    else input.take width ++ suffix

/-- Go 1.27.0 html/template/css.go:158. Emits hex escapes and inserts a
terminating space when the following input byte would extend the escape. -/
def cssEscaper (value : Value) : Bytes := cssEscapeBytes value.data.length value.data

private def identifierBytes (s : Bytes) : Bytes :=
  (s.filter fun b => b < 128 && b != 45 && CSSLexical.isCSSNmchar (Int.ofNat b)).map
    (fun b => if 65 ≤ b && b ≤ 90 then b+32 else b)

private def contains (s needle : Bytes) : Bool :=
  (List.range s.length).any fun i => needle.isPrefixOf (s.drop i)

private def forbiddenCSS : Bytes := [0,34,39,40,41,47,59,64,91,92,93,96,123,125,60,62]

/-- Go 1.27.0 html/template/css.go:221. Decodes CSS escapes and applies
the source byte and reduced-identifier checks to ordinary argument values. -/
def cssValueFilter (value : Value) : Bytes :=
  if value.kind == 1 then value.data
  else
    let decoded := (CSSLexical.decodeCSS value.data).1
    let id := identifierBytes decoded
    if decoded.any forbiddenCSS.contains || contains decoded [45,45] ||
      contains id (ascii "expression") || contains id (ascii "mozbinding") then
      ascii "ZgotmplZ"
    else decoded

theorem filterSrcsetElement_nil (s : Bytes) (left right : Int) :
    filterSrcsetElement s left right none = none := rfl

theorem srcsetFilterAndEscaper_trusted (s : Bytes) :
    srcsetFilterAndEscaper ⟨s,7⟩ = s := rfl

theorem cssEscaper_quote : cssEscaper ⟨[34,97],0⟩ = [92,50,50,32,97] := by decide

theorem cssValueFilter_trusted (s : Bytes) : cssValueFilter ⟨s,1⟩ = s := rfl

end GoLean.Html.Template.ResourceEscaping
