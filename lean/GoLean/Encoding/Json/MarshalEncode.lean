namespace GoLean.Encoding.Json

structure EncodeOptions where
  duplicates : Bool := false
  invalidUTF8 : Bool := false
  changesWhitespace : Bool := false
  legacy : Bool := false
  escapeHTML : Bool := false

/-- Go 1.27.0 encoding/json/v2/arshal.go:197–225. Option composition and
whitespace comparison supply the joined projection. Only options are restored. -/
def marshalEncode (original : EncodeOptions) (joined : Option EncodeOptions)
    (needName : Bool) (writer : σ)
    (encode : EncodeOptions → σ → σ × Option String) (transform : String → String) :
    EncodeOptions × σ × Option String :=
  let active := joined.getD original
  if joined.isSome && needName && original.duplicates != active.duplicates then
    (original, writer, some "duplicate")
  else if joined.isSome && needName && original.invalidUTF8 != active.invalidUTF8 then
    (original, writer, some "utf8")
  else if joined.isSome && active.changesWhitespace then
    (original, writer, some "whitespace")
  else
    let (next, err) := encode active writer
    (original, next, if active.legacy then err.map transform else err)

theorem marshalEncode_duplicatePriority (writer : σ)
    (encode : EncodeOptions → σ → σ × Option String) (transform : String → String) :
    marshalEncode {} (some {duplicates := true, invalidUTF8 := true, changesWhitespace := true})
      true writer encode transform = ({}, writer, some "duplicate") := rfl

theorem marshalEncode_whitespace (writer : σ)
    (encode : EncodeOptions → σ → σ × Option String) (transform : String → String) :
    marshalEncode {} (some {changesWhitespace := true}) false writer encode transform =
      ({}, writer, some "whitespace") := rfl

theorem marshalEncode_restores (writer next : σ) (original : EncodeOptions)
    (encode : EncodeOptions → σ → σ × Option String) (transform : String → String)
    (encoded : encode {escapeHTML := true} writer = (next, none)) :
    marshalEncode original (some {escapeHTML := true}) false writer encode transform =
      (original, next, none) := by
  simp [marshalEncode, encoded]

end GoLean.Encoding.Json
