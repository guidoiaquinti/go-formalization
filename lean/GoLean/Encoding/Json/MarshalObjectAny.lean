namespace GoLean.Encoding.Json

structure AnyObjectMember where
  name : String
  quotedName : String
  value : Except String String

private def appendAnyObject (buffer delimiter : String) :
    List AnyObjectMember → String × Option String
  | [] => (buffer ++ "}", none)
  | member :: rest =>
    let buffer := buffer ++ delimiter ++ member.quotedName
    match member.value with
    | .error err => (buffer, some err)
    | .ok token => appendAnyObject (buffer ++ ":" ++ token) "," rest

/-- Go 1.27.0 arshal_any.go:107–173, for compact root encoding.
Names are unique and valid UTF-8. Quoted names and element encodings are
supplied. In nondeterministic mode the list is the map traversal order. -/
def marshalObjectAny (obj : Option (List AnyObjectMember)) (nilAsNull deterministic : Bool) :
    String × Option String :=
  match obj with
  | none => if nilAsNull then ("null", none) else ("{}", none)
  | some [] => ("{}", none)
  | some members =>
    let ordered := if deterministic && members.length > 1 then
      members.mergeSort (fun a b => a.name ≤ b.name)
      else members
    appendAnyObject "{" "" ordered

theorem marshalObjectAny_emptyAsNull :
    marshalObjectAny none true true = ("null", none) ∧
      marshalObjectAny (some []) true true = ("{}", none) :=
  ⟨rfl, rfl⟩

theorem marshalObjectAny_deterministicErrorPrefix (nilAsNull : Bool) :
    marshalObjectAny
      (some [⟨"z", "\"z\"", .ok "17"⟩, ⟨"b", "\"b\"", .error "type"⟩,
        ⟨"a", "\"a\"", .ok "true"⟩]) nilAsNull true =
      ("{\"a\":true,\"b\"", some "type") := by
  cases nilAsNull <;> simp [marshalObjectAny, List.mergeSort, appendAnyObject]

end GoLean.Encoding.Json
