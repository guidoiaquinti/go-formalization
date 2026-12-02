namespace GoLean.Encoding.Json

private def appendAnyArray (buffer delimiter : String) :
    List (Except String String) → String × Option String
  | [] => (buffer ++ "]", none)
  | .error err :: _ => (buffer, some err)
  | .ok token :: rest => appendAnyArray (buffer ++ delimiter ++ token) "," rest

/-- Go 1.27.0 arshal_any.go:223–260. Models root output with compact
formatting and successful writes. Each element supplies its token or an
error that occurs before the element writes any bytes. -/
def marshalArrayAny (arr : Option (List (Except String String))) (nilAsNull : Bool) :
    String × Option String :=
  match arr with
  | none => if nilAsNull then ("null", none) else ("[]", none)
  | some [] => ("[]", none)
  | some elements => appendAnyArray "[" "" elements

theorem marshalArrayAny_emptyAsNull :
    marshalArrayAny none true = ("null", none) ∧ marshalArrayAny (some []) true = ("[]", none) :=
  ⟨rfl, rfl⟩

theorem marshalArrayAny_stopsBeforeClosing (first err : String)
    (rest : List (Except String String)) (nilAsNull : Bool) :
    marshalArrayAny (some (.ok first :: .error err :: rest)) nilAsNull =
      ("[" ++ first, some err) := rfl

end GoLean.Encoding.Json
