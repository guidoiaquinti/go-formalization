import GoLean.Encoding.Json.UnmarshalArrayAny

namespace GoLean.Encoding.Json

private def collectAnyObject (legacy : Bool) (closing : AnyArrayError)
    (fields : List (String × String)) (pending : AnyArrayError) :
    List (Except String (String × String × AnyArrayError)) →
      List (String × String) × AnyArrayError
  | [] => (fields.reverse, match closing with | .none => pending | err => err)
  | .error diagnostic :: _ => (fields.reverse, .fatal diagnostic)
  | .ok (name, value, err) :: rest =>
    if fields.any (fun field => field.1 == name) then
      (fields.reverse, .fatal "duplicate")
    else
      let fields := (name, value) :: fields
      match err with
      | .none => collectAnyObject legacy closing fields pending rest
      | .fatal _ => (fields.reverse, err)
      | .semantic _ =>
        if legacy then collectAnyObject legacy closing fields err rest
        else (fields.reverse, err)

/-- Go 1.27.0 arshal_any.go:177–214 and errors.go:62–65.
Names are supplied after decoding. The field list represents a map, and
the optional result distinguishes a nil map from an allocated empty map. -/
def unmarshalObjectAny (opening : Except String Unit) (legacy : Bool)
    (entries : List (Except String (String × String × AnyArrayError))) (closing : AnyArrayError) :
    Option (List (String × String)) × AnyArrayError :=
  match opening with
  | .error err => (none, .fatal err)
  | .ok () =>
    let (fields, err) := collectAnyObject legacy closing [] .none entries
    (some fields, err)

theorem unmarshalObjectAny_duplicate (name first second : String) (legacy : Bool)
    (err : AnyArrayError) :
    unmarshalObjectAny (.ok ()) legacy
      [.ok (name, first, .none), .ok (name, second, err)] .none =
      (some [(name, first)], .fatal "duplicate") := by
  simp [unmarshalObjectAny, collectAnyObject]

theorem unmarshalObjectAny_legacyKeepsLast (first second firstPointer secondPointer : String) :
    unmarshalObjectAny (.ok ()) true
      [.ok ("a", first, .semantic firstPointer), .ok ("b", second, .semantic secondPointer)] .none =
      (some [("a", first), ("b", second)], .semantic secondPointer) := rfl

end GoLean.Encoding.Json
