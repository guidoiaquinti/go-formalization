namespace GoLean.Encoding.Json

structure DecodeOptions where
  duplicates : Bool := false
  invalidUTF8 : Bool := false
  legacy : Bool := false
  caseInsensitive : Bool := false

/-- Go 1.27.0 encoding/json/v2/arshal.go:424–443. The joined options
are supplied; only the options are restored after the delegated operation. -/
def unmarshalDecode (original : DecodeOptions) (joined : Option DecodeOptions)
    (needName : Bool) (state : σ)
    (decode : DecodeOptions → σ → σ × Option String) (transform : String → String) :
    DecodeOptions × σ × Option String :=
  let active := joined.getD original
  if joined.isSome && needName && original.duplicates != active.duplicates then
    (original, state, some "duplicate")
  else if joined.isSome && needName && original.invalidUTF8 != active.invalidUTF8 then
    (original, state, some "utf8")
  else
    let (next, err) := decode active state
    (original, next, if active.legacy then err.map transform else err)

theorem unmarshalDecode_duplicatePriority (state : σ)
    (decode : DecodeOptions → σ → σ × Option String) (transform : String → String) :
    unmarshalDecode {} (some {duplicates := true, invalidUTF8 := true})
      true state decode transform = ({}, state, some "duplicate") := rfl

theorem unmarshalDecode_invalidUTF8 (state : σ)
    (decode : DecodeOptions → σ → σ × Option String) (transform : String → String) :
    unmarshalDecode {} (some {invalidUTF8 := true})
      true state decode transform = ({}, state, some "utf8") := rfl

theorem unmarshalDecode_restores (original : DecodeOptions) (state next : σ)
    (decode : DecodeOptions → σ → σ × Option String) (transform : String → String)
    (decoded : decode {caseInsensitive := true} state = (next, none)) :
    unmarshalDecode original (some {caseInsensitive := true}) false state decode transform =
      (original, next, none) := by
  simp [unmarshalDecode, decoded]

end GoLean.Encoding.Json
