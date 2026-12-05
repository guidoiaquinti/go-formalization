namespace GoLean.Encoding.Gob

structure Shape where
  kind : Nat
  first : Nat
  second : Nat

/-- Compatibility for basic array, slice and map elements after resolving aliases and pointers. -/
def decoderCompatibleType (target wire : Shape) : Bool :=
  if target.kind == 11 then true
  else if target.kind == 12 || target.kind != wire.kind then false
  else if target.kind < 8 then true
  else if target.kind == 9 then target.first == wire.first
  else target.first == wire.first && target.second == wire.second

private def unsignedPrefix : List Nat → Option (Nat × List Nat)
  | [] => none
  | head :: rest =>
    if head < 128 then some (head,rest)
    else
      let length := 256-head
      if length > 8 || rest.length < length then none
      else some ((rest.take length).foldl (fun value b => value*256+b) 0, rest.drop length)

/-- Singleton decoding with the compiled signed-int operation on a canonical payload. -/
def decoderDecodeSingle (payload : List Nat) : Option (Int × Nat) := do
  let (delta, rest) ← unsignedPrefix payload
  if delta != 0 then none
  else
    let (encoded, tail) ← unsignedPrefix rest
    let half := Int.ofNat (encoded / 2)
    return (if encoded % 2 == 0 then half else -half-1,tail.length)

theorem decoderCompatibleType_arrayLength :
    decoderCompatibleType ⟨8,2,1⟩ ⟨8,3,1⟩ = false := rfl
theorem decoderDecodeSingle_negative :
    decoderDecodeSingle [0,1] = some (-1,0) := rfl

end GoLean.Encoding.Gob
