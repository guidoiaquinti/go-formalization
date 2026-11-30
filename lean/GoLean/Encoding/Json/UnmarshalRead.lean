namespace GoLean.Encoding.Json

/-- Go 1.27.0 encoding/json/v2/arshal.go:386–395, 403–412, 451–484.
Both the buffered and streaming entry points delegate with last=true.
Destination validation, legacy lookahead, and typed decoding are supplied
operations. The tail result represents CheckEOF in jsontext/decode.go:806–819. -/
def unmarshalRead (legacy : Bool) (initial : σ) (referenceError : Option String)
    (lookahead : Option String) (decode : σ → σ × Option String)
    (tail : Option String) (transform : String → String) : σ × Option String :=
  let (value, err) :=
    if referenceError.isSome then (initial, referenceError)
    else if legacy && lookahead.isSome then (initial, lookahead)
    else
      let (updated, err) := decode initial
      (updated, if err.isSome then err else tail)
  (value, if legacy then err.map transform else err)

theorem unmarshalRead_tailErrorKeepsUpdate (initial updated : σ)
    (decode : σ → σ × Option String) (lookahead : Option String)
    (err : String) (transform : String → String)
    (decoded : decode initial = (updated, none)) :
    unmarshalRead false initial none lookahead decode (some err) transform =
      (updated, some err) := by
  simp [unmarshalRead, decoded]

theorem unmarshalRead_legacyLookaheadPreservesDestination (initial : σ)
    (decode : σ → σ × Option String) (tail : Option String)
    (err : String) (transform : String → String) :
    unmarshalRead true initial none (some err) decode tail transform =
      (initial, some (transform err)) := rfl

end GoLean.Encoding.Json
