namespace GoLean.Go.Types.SignatureString

abbrev Field := String × String

def field (f : Field) : String :=
  (if f.1 = "" then "" else f.1 ++ " ") ++ f.2

def tupleText (fields : List Field) : String :=
  "(" ++ String.intercalate ", " (fields.map field) ++ ")"

def genericText : List (List String × String) → String
  | [] => ""
  | groups => "[" ++ String.intercalate ", "
      (groups.map fun (names, bound) => String.intercalate ", " names ++ " " ++ bound) ++ "]"

def resultText : List Field → String
  | [] => ""
  | [(name, ty)] => if name = "" then " " ++ ty else " " ++ tupleText [(name, ty)]
  | fields => " " ++ tupleText fields

/-- The optional terminal parameter supplies its name, type text, and whether
    it is a direct slice. For a direct slice the supplied text is the element. -/
def render (groups : List (List String × String)) (params : List Field)
    (tail : Option (Field × Bool)) (results : List Field) : String :=
  let extra := tail.toList.map fun ((name, ty), slice) =>
    (name, if slice then "..." ++ ty else ty ++ "...")
  "func" ++ genericText groups ++ tupleText (params ++ extra) ++ resultText results

def fieldSpec (f : Field) : String :=
  if f.1 = "" then f.2 else f.1 ++ " " ++ f.2

private theorem field_eq_spec (f : Field) : field f = fieldSpec f := by
  by_cases h : f.1 = "" <;> simp [field, fieldSpec, h, String.append_assoc]

def tupleSpec (fields : List Field) : String :=
  "(" ++ String.intercalate ", " (fields.map fieldSpec) ++ ")"

private theorem tuple_eq_spec (fields : List Field) : tupleText fields = tupleSpec fields := by
  rw [tupleText, tupleSpec, show field = fieldSpec from funext field_eq_spec]

def genericSpec (groups : List (List String × String)) : String :=
  if groups.isEmpty then "" else "[" ++ String.intercalate ", "
    (groups.map fun (names, bound) => String.intercalate ", " names ++ " " ++ bound) ++ "]"

def resultSpec (results : List Field) : String :=
  if results.isEmpty then "" else
    " " ++ if results.length = 1 && (results.headD ("", "")).1 = "" then
      (results.headD ("", "")).2
    else tupleSpec results

theorem whole_frame (groups : List (List String × String)) (params : List Field)
    (tail : Option (Field × Bool)) (results : List Field) :
    render groups params tail results =
      "func" ++ genericSpec groups ++ tupleSpec
        (match tail with
        | none => params
        | some ((name, ty), true) => params ++ [(name, "..." ++ ty)]
        | some ((name, ty), false) => params ++ [(name, ty ++ "...")]) ++ resultSpec results := by
  have hg : genericText groups = genericSpec groups := by
    cases groups <;> simp [genericText, genericSpec]
  have hr : resultText results = resultSpec results := by
    cases results with
    | nil => simp [resultText, resultSpec]
    | cons f rest =>
      cases rest with
      | nil =>
        rcases f with ⟨name, ty⟩
        by_cases h : name = "" <;> simp [resultText, resultSpec, h, tuple_eq_spec]
      | cons g rest => simp [resultText, resultSpec, tuple_eq_spec]
  rw [render, hg, hr, tuple_eq_spec]
  cases tail with
  | none => simp
  | some f =>
    rcases f with ⟨⟨name, ty⟩, slice⟩
    cases slice <;> rfl

end GoLean.Go.Types.SignatureString
