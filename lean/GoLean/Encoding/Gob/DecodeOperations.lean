import GoLean.Encoding.Gob.DecodeCollections

namespace GoLean.Encoding.Gob

inductive DecodeOperation
  | signed | slice | array | bytes

/-- Selection for four ordinary destination kinds, after aliases are resolved. -/
def decoderDecOpFor : Nat → Option DecodeOperation
  | 0 => some .signed
  | 1 => some .slice
  | 2 => some .array
  | 3 => some .bytes
  | _ => none

/-- Selects the corresponding discard operation after wire type registration. -/
def decoderDecIgnoreOpFor : Nat → Option DecodeOperation
  | 0 => some .signed
  | 1 => some .slice
  | 2 => some .array
  | 3 => some .bytes
  | _ => none

def runDecoderOperation (op : DecodeOperation) (payload : List Nat) :
    Option (List Int × Nat) :=
  match op with
  | .signed => (decoderDecodeSingle (0 :: payload)).map fun (v,left) => ([v],left)
  | .slice => (decoderDecodeSlice payload 0 true).map fun r => (r.values,r.remaining)
  | .array => (decoderDecodeArray payload 3).toOption
  | .bytes => do
    let n :: rest := payload | none
    if n > rest.length then none
    else return ((rest.take n).map Int.ofNat,rest.length-n)

theorem decoderDecOpFor_array :
    (decoderDecOpFor 2).bind (fun op => runDecoderOperation op [3,0,1,2]) =
      some ([0,-1,1],0) := rfl
theorem decoderDecIgnoreOpFor_missing : decoderDecIgnoreOpFor 4 = none := rfl

end GoLean.Encoding.Gob
