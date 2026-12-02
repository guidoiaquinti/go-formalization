namespace GoLean.Encoding.Json

inductive AnyValueToken where
  | null
  | boolean (value : Bool)
  | string (unquoted : String)
  | number (spelling parsed : String) (outOfRange : Bool)

inductive AnyValueKind where
  | object
  | array
  | scalar (token : Except String AnyValueToken)

/-- Dispatch in Go 1.27.0 src/encoding/json/v2/arshal_any.go, lines 64–103.
The pair records the typed result and diagnostic class. Container results,
token reading, string unquoting, and float parsing are supplied by the caller. -/
def unmarshalValueAny (kind : AnyValueKind) (rawNumber : Bool)
    (object array : String × String) : String × String :=
  match kind with
  | .object => object
  | .array => array
  | .scalar (.error err) => ("nil", err)
  | .scalar (.ok token) =>
    match token with
    | .null => ("nil", "ok")
    | .boolean b => (s!"bool:{b}", "ok")
    | .string s => ("string:" ++ s, "ok")
    | .number spelling parsed outOfRange =>
      if rawNumber then ("raw:" ++ spelling, "ok")
      else ("float:" ++ parsed, if outOfRange then "range" else "ok")

theorem unmarshalValueAny_raw (spelling parsed : String) (outOfRange : Bool)
    (object array : String × String) :
    unmarshalValueAny (.scalar (.ok (.number spelling parsed outOfRange))) true object array =
      ("raw:" ++ spelling, "ok") := rfl

theorem unmarshalValueAny_range (spelling parsed : String) (object array : String × String) :
    unmarshalValueAny (.scalar (.ok (.number spelling parsed true))) false object array =
      ("float:" ++ parsed, "range") := rfl

end GoLean.Encoding.Json
