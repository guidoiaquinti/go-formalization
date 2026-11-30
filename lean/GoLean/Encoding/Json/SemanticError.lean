namespace GoLean.Encoding.Json

/-- Go 1.27.0 encoding/json/v2/errors.go:335–440, for an empty action,
short Go type names, and an ordinary or absent cause. The modal and
quoted pointer are supplied by the caller. -/
def semanticErrorText (modal : String) (kind : Char) (raw : String)
    (goType quotedPointer : Option String) (offset : Int) (cause : Option String) : String :=
  let kindName := match kind with
    | 'n' => " JSON null"
    | 'f' | 't' => " JSON boolean"
    | '"' => " JSON string"
    | '0' => " JSON number"
    | '{' | '}' => " JSON object"
    | '[' | ']' => " JSON array"
    | _ => ""
  let valueText := if raw.utf8ByteSize > 0 && raw.utf8ByteSize < 100 then " " ++ raw else ""
  let typeText := match goType with
    | none => ""
    | some name => (if kindName.isEmpty then "" else " with") ++ " Go " ++ name
  let whereText := match quotedPointer with
    | some ptr => " within " ++ ptr
    | none => if offset > 0 then " after offset " ++ toString offset else ""
  let causeText := cause.elim "" (": " ++ ·)
  "json: " ++ modal ++ " handle" ++ kindName ++ valueText ++ typeText ++ whereText ++ causeText

theorem semanticErrorText_omitsLongValue (modal raw : String) (kind : Char)
    (goType pointer cause : Option String) (offset : Int)
    (long : 100 ≤ raw.utf8ByteSize) :
    semanticErrorText modal kind raw goType pointer offset cause =
      semanticErrorText modal kind "" goType pointer offset cause := by
  have tooLong : ¬ raw.utf8ByteSize < 100 := Nat.not_lt.mpr long
  have emptySize : "".utf8ByteSize = 0 := rfl
  simp [semanticErrorText, tooLong, emptySize]

theorem semanticErrorText_pointerPrecedence (modal raw pointer : String) (kind : Char)
    (goType cause : Option String) (offset other : Int) :
    semanticErrorText modal kind raw goType (some pointer) offset cause =
      semanticErrorText modal kind raw goType (some pointer) other cause := rfl

end GoLean.Encoding.Json
