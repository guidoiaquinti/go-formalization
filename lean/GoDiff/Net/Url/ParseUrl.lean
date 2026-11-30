import GoLean.Net.Url.ParseUrl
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

private def plain : Except URLParseError URLRender → String
  | .ok u => urlWire u
  | .error fault => errorWire fault

private def wrapped : Except URLParseDiagnostic URLRender → String
  | .ok u => urlWire u
  | .error (input, fault) => "parse:" ++ wire input ++ ":" ++ errorWire fault

def main : IO Unit := runTuple fun row => do
  let strict :: input := row | throw (IO.userError "expected strict flag")
  let input ← input.mapM (wordInput 8)
  let strict := strict == 1
  return String.intercalate "~" [plain (parseURL strict false input), plain (parseURL strict true input),
    wrapped (urlParseReference strict input), wrapped (urlParseRequestURI strict input)]
