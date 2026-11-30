import GoLean.Net.Url.UnmarshalBinary
import GoDiff.Math.Bits.Tuple

open GoLean.Net.Url

private def wire (bytes : URLBytes) : String :=
  String.intercalate "," (bytes.map (toString ∘ BitVec.toNat))

private def stateWire : Option URLRender → String
  | none => "nil"
  | some u =>
    let kind := u.credentials.map (fun p => if p.passwordSet then 2 else 1) |>.getD 0
    let flags := 1 + 4 * kind + (if u.omitHost then 1 else 0) + (if u.forceQuery then 2 else 0)
    let user := u.credentials.map Userinfo.username |>.getD []
    let password := u.credentials.map Userinfo.password |>.getD []
    String.intercalate "|" (toString flags :: [u.scheme, u.opaquePart, user, password,
      u.host, u.path.decoded, u.path.raw, u.query, u.fragment.decoded, u.fragment.raw].map wire)

private def readField : List Int → IO (URLBytes × List Int)
  | [] => throw (IO.userError "missing byte field")
  | size :: rest => do
    let bytes ← (rest.take size.toNat).mapM (wordInput 8)
    return (bytes, rest.drop size.toNat)

private def readFields : Nat → List Int → IO (List URLBytes × List Int)
  | 0, row => pure ([], row)
  | n + 1, row => do
    let (field, rest) ← readField row
    let (fields, unread) ← readFields n rest
    return (field :: fields, unread)

private def readState (row : List Int) : IO (Option URLRender × List Int) := do
  let tag :: cells := row | throw (IO.userError "missing state tag")
  if tag == 0 then return (none, cells)
  let (fields, rest) ← readFields 10 cells
  let [scheme, opaquePart, user, password, host, path, rawPath, query, fragment, rawFragment] := fields
    | throw (IO.userError "missing state fields")
  let flags := tag.toNat - 1
  let kind := flags / 4
  let credentials := if kind == 0 then none else some ⟨user, password, kind == 2⟩
  return (some ⟨scheme, opaquePart, credentials, host, ⟨path, rawPath⟩,
    flags % 2 == 1, flags / 2 % 2 == 1, query, ⟨fragment, rawFragment⟩⟩, rest)

def main : IO Unit := runTuple fun row => do
  let (prior, rest) ← readState row
  let (next, detail) ← readState rest
  let parsed ← match next with
    | some state => pure (.ok state)
    | none => do
      let (errorBytes, _) ← readField detail
      pure (.error errorBytes)
  match urlUnmarshalBinary prior parsed with
  | .nilReceiver => return "panic"
  | .applied state => return "ok|" ++ stateWire (some state)
  | .rejected errorBytes state => return "error|" ++ wire errorBytes ++ "|" ++ stateWire state
