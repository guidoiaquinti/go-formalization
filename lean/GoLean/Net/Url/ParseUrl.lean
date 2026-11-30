import GoLean.Net.Url.ParseAuthority
import GoLean.Net.Url.Serialize

namespace GoLean.Net.Url

inductive URLParseError where
  | control
  | emptyRequest
  | missingScheme
  | invalidRequest
  | relativeColon
  | authority (fault : ParseAuthorityError)
  | escapedPart (fault : UnescapeError)

private def cutByte (raw : URLBytes) (byte : BitVec 8) : URLBytes × URLBytes :=
  match raw.findIdx? (· == byte) with
  | none => (raw, [])
  | some i => (raw.take i, raw.drop (i + 1))

private def lowerAscii (byte : BitVec 8) : BitVec 8 :=
  if 65 ≤ byte.toNat && byte.toNat ≤ 90 then byte + 32 else byte

private def parsePart (raw : URLBytes) (mode : Encoding) : Except URLParseError URLPart := do
  let decoded ← (unescape raw mode).mapError URLParseError.escapedPart
  return ⟨decoded, if escape decoded mode == raw then [] else raw⟩

/-- Go 1.27.0 src/net/url/url.go:432–510. Parsing operates on raw bytes.
    The core parser does not split fragments. -/
def parseURL (strictColons viaRequest : Bool) (raw : URLBytes) : Except URLParseError URLRender := do
  if stringContainsCTLByte raw then throw .control
  if raw.isEmpty && viaRequest then throw .emptyRequest
  if raw == [42] then return { path := ⟨[42], []⟩ }
  let some (scheme, rest) := getScheme raw | throw .missingScheme
  let scheme := scheme.map lowerAscii
  let (pathRaw, query) := cutByte rest 63
  let forceQuery := rest.getLast? == some 63 && (rest.filter (· == 63)).length == 1
  let initial : URLRender := { scheme := scheme, query := query, forceQuery := forceQuery }
  let rooted := pathRaw.head? == some 47
  if !rooted then
    if !scheme.isEmpty then return { initial with opaquePart := pathRaw }
    if viaRequest then throw .invalidRequest
    if ((cutByte pathRaw 47).1).contains 58 then throw .relativeColon
  let hasAuthority := (!scheme.isEmpty || (!viaRequest && pathRaw.take 3 != [47, 47, 47])) &&
    pathRaw.take 2 == [47, 47]
  let (initial, pathRaw) ←
    if hasAuthority then do
      let suffix := pathRaw.drop 2
      let authority := suffix.takeWhile (· != 47)
      let (credentials, host) ← (parseAuthority strictColons scheme authority).mapError URLParseError.authority
      pure ({ initial with credentials := credentials, host := host }, suffix.drop authority.length)
    else pure ({ initial with omitHost := !scheme.isEmpty && rooted }, pathRaw)
  let path ← parsePart pathRaw encodePath
  return { initial with path := path }

abbrev URLParseDiagnostic := URLBytes × URLParseError

/-- Go 1.27.0 src/net/url/url.go:399–413. The diagnostic stores the
    fragment-free input for core failures and the full input for fragment failures. -/
def urlParseReference (strictColons : Bool) (raw : URLBytes) :
    Except URLParseDiagnostic URLRender := do
  let (head, fragment) := cutByte raw 35
  let url ← (parseURL strictColons false head).mapError (head, ·)
  if fragment.isEmpty then return url
  let part ← (parsePart fragment encodeFragment).mapError (raw, ·)
  return { url with fragment := part }

/-- Go 1.27.0 src/net/url/url.go:420–426. Request mode uses the entire input. -/
def urlParseRequestURI (strictColons : Bool) (raw : URLBytes) :
    Except URLParseDiagnostic URLRender :=
  (parseURL strictColons true raw).mapError (raw, ·)

theorem parseURL_control (setting request : Bool) (raw : URLBytes)
    (bad : stringContainsCTLByte raw = true) : parseURL setting request raw = .error .control := by
  unfold parseURL
  rw [bad]
  rfl

theorem parseURL_requestEmpty (setting : Bool) : parseURL setting true [] = .error .emptyRequest := rfl

theorem parseURL_star (setting request : Bool) :
    parseURL setting request [42] = .ok { path := ⟨[42], []⟩ } := rfl

theorem urlParseReference_coreError (setting : Bool) :
    urlParseReference setting [58, 35, 37] = .error ([58], .missingScheme) := rfl

theorem urlParseReference_fragmentError (setting : Bool) :
    urlParseReference setting [47, 35, 37] = .error ([47, 35, 37], .escapedPart (.escape [37])) := rfl

theorem urlParseRequestURI_empty (setting : Bool) :
    urlParseRequestURI setting [] = .error ([], .emptyRequest) := rfl

theorem urlParseRequestURI_hashPath (setting : Bool) :
    urlParseRequestURI setting [47, 35, 120] =
      .ok { path := ⟨[47, 35, 120], [47, 35, 120]⟩ } := rfl

end GoLean.Net.Url
