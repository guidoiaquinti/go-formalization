import GoLean.Html.Template.CSSLexical
import GoLean.Strconv.QuoteRune

namespace GoLean.Html.Template.URLProcessing

private def ascii (s : String) : List Nat := s.toUTF8.data.toList.map UInt8.toNat

private def foldScheme : Nat → List Nat → List Nat
  | 0, _ | _, [] => []
  | fuel + 1, byte :: tail =>
    let input := byte :: tail
    let (r, width) := GoLean.Unicode.Utf8.decodeRuneInString input
    let lower :=
      if 65 ≤ r && r ≤ 90 then r + 32
      else if r == 0x017f then 115
      else if r == 0x212a then 107
      else r
    lower :: foldScheme fuel (input.drop width)

/-- Go 1.27.0 html/template/url.go:47–53. The allowed spellings are
ASCII and require only the narrow Unicode equivalence into ASCII. -/
def isSafeURL (input : List Nat) : Bool :=
  let scheme := input.takeWhile (· != 58)
  if scheme.length < input.length && !scheme.contains 47 then
    (["http", "https", "mailto"].map ascii).contains (foldScheme scheme.length scheme)
  else true

private def unreserved (byte : Nat) : Bool :=
  (48 ≤ byte && byte ≤ 57) || (65 ≤ byte && byte ≤ 90) || (97 ≤ byte && byte ≤ 122) ||
    (ascii "-._~").contains byte

private def preserve (norm : Bool) (byte : Nat) (tail : List Nat) : Bool :=
  unreserved byte || (norm &&
    ((ascii "!#$&*+,/:;=?@[]").contains byte ||
      (byte == 37 && match tail with
       | a :: b :: _ => CSSLexical.isHex a && CSSLexical.isHex b
       | _ => false)))

private def encoded (norm : Bool) : List Nat → List Nat × Bool
  | [] => ([], false)
  | first :: tail =>
    let (suffix, changed) := encoded norm tail
    if preserve norm first tail then (first :: suffix, changed)
    else (37 :: GoLean.Strconv.QuoteRune.hexDigits 2 first ++ suffix, true)

/-- Go 1.27.0 html/template/url.go:87–141. A nil builder panics at Grow.
The builder's allocation is projected to its visible prefix. -/
def processURLOnto (input : List Nat) (norm : Bool) (builder : Option (List Nat)) :
    Option (List Nat × Bool) := do
  let dst ← builder
  let (output, changed) := encoded norm input
  return (dst ++ output, changed)

structure URLArgument where
  bytes : List Nat
  trusted : Bool

/-- Go 1.27.0 html/template/url.go:34–43. The argument projection
covers one string or one typed template.URL. -/
def urlFilter (arg : URLArgument) : List Nat :=
  if arg.trusted || isSafeURL arg.bytes then arg.bytes else ascii "#ZgotmplZ"

/-- Go 1.27.0 html/template/url.go:73–84. -/
def urlProcessor (norm : Bool) (arg : URLArgument) : List Nat :=
  match processURLOnto arg.bytes (norm || arg.trusted) (some []) with
  | some (output, true) => output
  | _ => arg.bytes

/-- Go 1.27.0 html/template/url.go:58–60. -/
def urlEscaper := urlProcessor false

/-- Go 1.27.0 html/template/url.go:67–69. -/
def urlNormalizer := urlProcessor true

theorem isSafeURL_https (tail : List Nat) :
    isSafeURL ([72, 84, 84, 80, 83, 58] ++ tail) = true := by
  simp [isSafeURL]
  exact Or.inr (Or.inl rfl)

theorem processURLOnto_nil (input : List Nat) (normal : Bool) :
    processURLOnto input normal none = none := rfl

theorem processURLOnto_prefix (input prefixBytes : List Nat) (normal : Bool) :
    (processURLOnto input normal (some prefixBytes)).map (fun result => result.1.take prefixBytes.length) =
      some prefixBytes := by
  simp [processURLOnto]

theorem urlFilter_trusted (bytes : List Nat) : urlFilter ⟨bytes, true⟩ = bytes := rfl

theorem urlProcessor_trusted (bytes : List Nat) (normal : Bool) :
    urlProcessor normal ⟨bytes, true⟩ = urlProcessor true ⟨bytes, true⟩ := by
  cases normal <;> rfl

theorem urlEscaper_trusted (bytes : List Nat) :
    urlEscaper ⟨bytes, true⟩ = urlNormalizer ⟨bytes, true⟩ :=
  urlProcessor_trusted bytes false

theorem urlNormalizer_percent : urlNormalizer ⟨[37, 65, 70], false⟩ = [37, 65, 70] := rfl

end GoLean.Html.Template.URLProcessing
