import GoLean.Net.Url.PackageJoinPath
import GoDiff.Math.Bits.Tuple

open GoLean.Net.Url

private def unpack : List Int → IO (List URLBytes)
  | [] => pure []
  | length :: rest => do
    let field ← (rest.take length.toNat).mapM (wordInput 8)
    return field :: (← unpack (rest.drop length.toNat))
termination_by row => row.length
decreasing_by
  simp
  omega

private def wire (bytes : URLBytes) : String :=
  String.intercalate "," (bytes.map (toString ∘ BitVec.toNat))

def main : IO Unit := runTuple fun row => do
  let branch :: fields := row | throw (IO.userError "expected parser status")
  let fields ← unpack fields
  let (parsed, elements) ←
    if branch == 0 then
      match fields with
      | detail :: rest => pure (.error detail, rest)
      | [] => throw (IO.userError "expected parser error")
    else
      match fields with
      | scheme :: opaquePart :: user :: password :: host :: path :: rawPath ::
          query :: fragment :: rawFragment :: rest =>
        let flags := branch.toNat - 1
        let kind := flags / 4
        let credentials := if kind == 0 then none else some ⟨user, password, kind == 2⟩
        pure (.ok ⟨scheme, opaquePart, credentials, host, ⟨path, rawPath⟩,
          flags % 2 == 1, flags / 2 % 2 == 1, query, ⟨fragment, rawFragment⟩⟩, rest)
      | _ => throw (IO.userError "expected URL fields")
  match packageJoinPath parsed elements with
  | some (.ok output) => return "ok:" ++ wire output
  | some (.error (.parse detail)) => return "parse:" ++ wire detail
  | some (.error (.join (.escape detail))) => return "escape:" ++ wire detail
  | some (.error (.join (.host b))) => return s!"host:{b.toNat}"
  | none => throw (IO.userError "missing joined path")
