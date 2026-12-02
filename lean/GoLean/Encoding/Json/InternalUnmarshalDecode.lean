namespace GoLean.Encoding.Json

/-- Go 1.27.0 encoding/json/v2/arshal.go:446–485.
Projects value/offset into the supplied state, with lookahead, callbacks
and final EOF check supplied by the decoder. -/
def internalUnmarshalDecode (valid legacy last : Bool) (initial : σ)
    (lookahead : Option String) (fallback : σ → σ × Option String)
    (custom : Option (σ → σ × Option String)) (checkEOF : Option String) :
    σ × Option String :=
  let normalize (err : String) := if last && err == "eof" then "unexpected" else err
  if !valid then (initial, some "reference")
  else if legacy && lookahead.isSome then (initial, lookahead.map normalize)
  else
    let (state, result) := (custom.getD fallback) initial
    match result with
    | some err => (state, some (normalize err))
    | none => (state, if last then checkEOF else none)

theorem internalUnmarshalDecode_invalid (legacy last : Bool) (initial : σ)
    (lookahead checkEOF : Option String) (fallback : σ → σ × Option String)
    (custom : Option (σ → σ × Option String)) :
    internalUnmarshalDecode false legacy last initial lookahead fallback custom checkEOF =
      (initial, some "reference") := rfl

theorem internalUnmarshalDecode_finalLegacyEOF (initial : σ)
    (fallback : σ → σ × Option String) (custom : Option (σ → σ × Option String))
    (checkEOF : Option String) :
    internalUnmarshalDecode true true true initial (some "eof") fallback custom checkEOF =
      (initial, some "unexpected") := rfl

end GoLean.Encoding.Json
