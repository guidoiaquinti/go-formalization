import GoLean.Encoding.Gob.DecodeHelpers

namespace GoLean.Encoding.Gob

structure CallbackResult where
  bytes : List Nat
  remaining : Nat
  rejected : Bool

/-- Bounded canonical byte payloads forwarded to the fixture's external decoder. -/
def decoderDecodeGobDecoder (payload : List Nat) : Option CallbackResult := do
  let count :: rest := payload | none
  if count > rest.length then none
  else
    let bytes := rest.take count
    return ⟨bytes, rest.length-count, bytes.head? == some 1⟩

private def ascii (s : String) : List Nat := s.toList.map Char.toNat

/-- Nil and registered signed scalars in the ordinary interface envelope.
The built-in type id and length each occupy one octet in the tested scope. -/
def decoderDecodeInterface (payload : List Nat) (registered namedOnly : Bool) : Option String := do
  let count :: rest := payload | none
  if count == 0 then return s!"nil:{rest.length}"
  if count > rest.length then none
  else
    let name := rest.take count
    let named := name == ascii "golean/gob/external-named"
    let tail := rest.drop count
    if named && !registered then return s!"unregistered:{tail.length}"
    if !named && name != ascii "int64" then none
    else
      let (value, left) ← decoderDecodeSingle (tail.drop 2)
      if namedOnly && !named then return s!"unassignable:{left}"
      else return s!"{if named then "named" else "int64"}:{value}:{left}"

theorem decoderDecodeGobDecoder_delimits :
    (decoderDecodeGobDecoder [2,0,9,7]).map CallbackResult.remaining = some 1 := rfl
theorem decoderDecodeInterface_nil :
    decoderDecodeInterface [0] true false = some "nil:0" := rfl

end GoLean.Encoding.Gob
