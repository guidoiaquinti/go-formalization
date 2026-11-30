namespace GoLean.Encoding.Json

structure FreshDecoder where
  reader : Nat
  unread : List Nat
  offset : Nat
  depth : Nat
  allowDuplicateNames : Bool
  allowInvalidUTF8 : Bool

-- https://github.com/golang/go/blob/go1.27.0/src/encoding/json/jsontext/decode.go#L149-L155
def resetDecoderState (reader : Nat) (buffer : List Nat)
    (updates : List (Bool × Bool)) : FreshDecoder :=
  let (dup, utf8) := updates.foldl (fun (dup, utf8) (isUTF8, value) =>
    if isUTF8 then (dup, value) else (value, utf8)) (false, false)
  ⟨reader, buffer, 0, 1, dup, utf8⟩

-- A reader identity can represent a typed nil. Only the absent interface
-- causes Reset to panic. Option updates are projected onto the two flags.
-- https://github.com/golang/go/blob/go1.27.0/src/encoding/json/jsontext/decode.go#L122-L154
def newTextDecoder (reader : Option Nat) (updates : List (Bool × Bool)) :
    Except String FreshDecoder :=
  match reader with
  | none => .error "jsontext: invalid nil io.Reader"
  | some id => .ok (resetDecoderState id [] updates)

theorem newTextDecoder_nil (updates : List (Bool × Bool)) :
    newTextDecoder none updates = .error "jsontext: invalid nil io.Reader" := rfl

theorem newTextDecoder_fresh (id : Nat) (updates : List (Bool × Bool)) :
    (newTextDecoder (some id) updates).map (fun d => (d.reader, d.unread, d.offset, d.depth)) =
      .ok (id, [], 0, 1) := by
  unfold newTextDecoder resetDecoderState
  cases updates.foldl (fun (dup, utf8) (isUTF8, value) =>
    if isUTF8 then (dup, value) else (value, utf8)) (false, false)
  rfl

-- https://github.com/golang/go/blob/go1.27.0/src/encoding/json/jsontext/decode.go#L132-L154
def resetTextDecoder (valid oldBytesBuffer withinArshal : Bool) (oldCapacity : Nat)
    (reader : Option Nat) (updates : List (Bool × Bool)) :
    Except String (FreshDecoder × Nat) := do
  if !valid then throw "jsontext: invalid nil Decoder"
  else if reader.isNone then throw "jsontext: invalid nil io.Reader"
  else if withinArshal then throw "jsontext: cannot reset Decoder passed to json.UnmarshalerFrom"
  else
    let state ← newTextDecoder reader updates
    return (state, if oldBytesBuffer then 0 else oldCapacity)

theorem resetTextDecoder_nilPrecedence (alias within : Bool) (capacity : Nat)
    (reader : Option Nat) (updates : List (Bool × Bool)) :
    resetTextDecoder false alias within capacity reader updates =
      .error "jsontext: invalid nil Decoder" := rfl

theorem resetTextDecoder_dropsAliasedStorage (capacity id : Nat) (updates : List (Bool × Bool)) :
    (resetTextDecoder true true false capacity (some id) updates).map Prod.snd = .ok 0 := by
  unfold resetTextDecoder newTextDecoder resetDecoderState
  cases updates.foldl (fun (dup, utf8) (isUTF8, value) =>
    if isUTF8 then (dup, value) else (value, utf8)) (false, false)
  rfl

theorem resetDecoderState_startsAtBuffer (reader : Nat) (buffer : List Nat)
    (updates : List (Bool × Bool)) :
    let d := resetDecoderState reader buffer updates
    d.reader = reader ∧ d.unread = buffer ∧ d.offset = 0 ∧ d.depth = 1 := by
  unfold resetDecoderState
  cases updates.foldl (fun (dup, utf8) (isUTF8, value) =>
    if isUTF8 then (dup, value) else (value, utf8)) (false, false)
  exact ⟨rfl, rfl, rfl, rfl⟩

end GoLean.Encoding.Json
