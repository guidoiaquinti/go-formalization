namespace GoLean.Encoding.Json

inductive AnyArrayError where
  | none
  | semantic (pointer : String)
  | fatal (diagnostic : String)

def AnyArrayError.describe : AnyArrayError → String
  | .none => "ok"
  | .semantic pointer => "range:" ++ pointer
  | .fatal diagnostic => diagnostic

private def collectAnyArray (legacy : Bool) (closing : AnyArrayError)
    (values : List String) (pending : AnyArrayError) :
    List (String × AnyArrayError) → List String × AnyArrayError
  | [] => (values.reverse, match closing with | .none => pending | err => err)
  | (value, err) :: rest =>
    let values := value :: values
    match err with
    | .none => collectAnyArray legacy closing values pending rest
    | .fatal _ => (values.reverse, err)
    | .semantic _ =>
      if legacy then
        let first := match pending with | .none => err | _ => pending
        collectAnyArray legacy closing values first rest
      else (values.reverse, err)

/-- Go 1.27.0 arshal_any.go:266–287 and errors.go:62–65.
Opening and closing reads and element decoding are supplied. A wrong opening
kind is outside the domain. The optional list distinguishes a nil slice. -/
def unmarshalArrayAny (opening : Except String Unit) (legacy : Bool)
    (elements : List (String × AnyArrayError)) (closing : AnyArrayError) :
    Option (List String) × AnyArrayError :=
  match opening with
  | .error err => (none, .fatal err)
  | .ok () =>
    let (values, err) := collectAnyArray legacy closing [] .none elements
    (some values, err)

theorem unmarshalArrayAny_modernStops (value pointer : String)
    (rest : List (String × AnyArrayError)) (closing : AnyArrayError) :
    unmarshalArrayAny (.ok ()) false ((value, .semantic pointer) :: rest) closing =
      (some [value], .semantic pointer) := rfl

theorem unmarshalArrayAny_legacyKeepsFirst (first second firstPointer secondPointer : String) :
    unmarshalArrayAny (.ok ()) true
      [(first, .semantic firstPointer), (second, .semantic secondPointer)] .none =
      (some [first, second], .semantic firstPointer) := rfl

end GoLean.Encoding.Json
