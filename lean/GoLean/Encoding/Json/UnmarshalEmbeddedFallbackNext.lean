import GoLean.Encoding.Json.Wire.Lexical

namespace GoLean.Encoding.Json

inductive EmbeddedFallbackDestination where
  | raw (bytes : List Nat)
  | map (entries : List (String × Int))

/-- Go 1.27.0 arshal_embedded.go:169–228. Field lookup and allocation are
assumed to succeed. The raw read and delegated map decoder are supplied.
Errors carry diagnostic categories. -/
def unmarshalEmbeddedFallbackNext (dest : EmbeddedFallbackDestination)
    (quoted : List Nat) (name : String) (readValue : Except String (List Nat))
    (decode : Int → Int × String) : EmbeddedFallbackDestination × String :=
  match dest with
  | .raw bytes =>
    let trimmed := Wire.trimSuffixWhitespace bytes
    if !bytes.isEmpty && !Wire.hasSuffixByte trimmed 125 then (.raw trimmed, "object")
    else
      let opened := if bytes.isEmpty then [123] else Wire.trimSuffixWhitespace trimmed.dropLast
      let separator := if Wire.hasSuffixByte opened 44 || Wire.hasSuffixByte opened 123 then [] else [44]
      let extended := opened ++ separator ++ quoted ++ [58]
      match readValue with
      | .error status => (.raw extended, status)
      | .ok token => (.raw (extended ++ token ++ [125]), "ok")
  | .map entries =>
    let old := (entries.find? (fun entry => entry.1 == name)).map Prod.snd
    let (value, status) := decode (old.getD 0)
    (.map ((name, value) :: entries.filter (fun entry => entry.1 != name)), status)

theorem unmarshalEmbeddedFallbackNext_rawReadError (quoted : List Nat) (name err : String)
    (decode : Int → Int × String) :
    unmarshalEmbeddedFallbackNext (.raw []) quoted name (.error err) decode =
      (.raw ([123] ++ quoted ++ [58]), err) := rfl

theorem unmarshalEmbeddedFallbackNext_mapStoresResult (entries : List (String × Int))
    (quoted : List Nat) (name err : String) (readValue : Except String (List Nat)) (value : Int) :
    unmarshalEmbeddedFallbackNext (.map entries) quoted name readValue (fun _ => (value, err)) =
      (.map ((name, value) :: entries.filter (fun entry => entry.1 != name)), err) := rfl

end GoLean.Encoding.Json
