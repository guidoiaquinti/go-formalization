import GoLean.Net.Url.ResolveReference
import GoDiff.Math.Bits.Tuple

open GoLean.Net.Url

private def naturals (bytes : List Nat) : String := String.intercalate "," (bytes.map toString)
private def wire (bytes : URLBytes) : String := naturals (bytes.map BitVec.toNat)

private def escaping : UnescapeError → String
  | .escape raw => "escape:" ++ wire raw
  | .host byte => "host:" ++ toString byte.toNat

private def authority : ParseAuthorityError → String
  | .userinfo => "userinfo"
  | .escape fault => escaping fault
  | .host .literal => "literal"
  | .host .bracket => "bracket"
  | .host (.port raw) => "port:" ++ wire raw
  | .host (.escaping fault) => escaping fault
  | .host (.address detail) => "address:" ++ naturals detail

private def errorWire : URLParseError → String
  | .control => "control"
  | .emptyRequest => "empty"
  | .missingScheme => "scheme"
  | .invalidRequest => "request"
  | .relativeColon => "colon"
  | .authority fault => authority fault
  | .escapedPart fault => escaping fault

private def urlWire (u : URLRender) : String :=
  let (name, password, kind) := match u.credentials with
    | none => ([], [], "none")
    | some v => (v.username, v.password, toString v.passwordSet)
  String.intercalate "|" ("ok" ::
    ([u.scheme, u.opaquePart, name, password, u.host, u.path.decoded, u.path.raw,
      u.query, u.fragment.decoded, u.fragment.raw].map wire) ++
    [kind, toString u.omitHost, toString u.forceQuery])

private def readFields : Nat → List Int → IO (List URLBytes × List Int)
  | 0, input => pure ([], input)
  | n + 1, width :: input => do
    let bytes ← (input.take width.toNat).mapM (wordInput 8)
    let (more, rest) ← readFields n (input.drop width.toNat)
    return (bytes :: more, rest)
  | _ + 1, [] => throw (IO.userError "missing input width")

private def readURL (input : List Int) : IO (Option URLRender × List Int) := do
  let tag :: input := input | throw (IO.userError "missing URL tag")
  if tag == 0 then return (none, input)
  let (data, rest) ← readFields 10 input
  let [scheme, opaquePart, user, password, host, path, rawPath, query, fragment, rawFragment] := data
    | throw (IO.userError "missing URL fields")
  let flags := tag.toNat - 1
  let kind := flags / 4
  let credentials := if kind == 0 then none else some ⟨user, password, kind == 2⟩
  return (some ⟨scheme, opaquePart, credentials, host, ⟨path, rawPath⟩, flags % 2 == 1,
    flags / 2 % 2 == 1, query, ⟨fragment, rawFragment⟩⟩, rest)

def main : IO Unit := runTuple fun row => do
  let strict :: fields := row | throw (IO.userError "missing strict flag")
  let (base, rest) ← readURL fields
  let (ref, raw) ← readURL rest
  let raw ← raw.mapM (wordInput 8)
  let resolution := (urlResolveReference base ref).map urlWire |>.getD "panic"
  let parsed := match urlMethodParse (strict == 1) base raw with
    | .nilReceiver => "panic"
    | .parsed url => urlWire url
    | .rejected (input, fault) => "parse:" ++ wire input ++ ":" ++ errorWire fault
  return resolution ++ "~" ++ parsed
