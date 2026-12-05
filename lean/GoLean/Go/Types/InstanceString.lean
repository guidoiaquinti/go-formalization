import GoLean.Go.Types.BindAndList

namespace GoLean.Go.Types.InstanceString

open GoLean.Go.Types.BindAndList (typeListString)

inductive TypeDisplay where
  | absent
  | typedNil
  | printed (text : String)

private def printType : TypeDisplay → String
  | .absent => "%!s(<nil>)"
  | .typedNil => "<nil>"
  | .printed text => text

/-- Go 1.27.0, go/types/api.go:448–450. The TypeList presentation is
immediately followed by the instantiated type's presentation. -/
def render (args : Option (List String)) (typ : TypeDisplay) : String :=
  (typeListString (args.map (List.map some))).getD "<nil>" ++ printType typ

private theorem typeList_project (args : List String) :
    typeListString (some (args.map some)) =
      some ("[" ++ String.intercalate ", " args ++ "]") := by
  have mapped : (args.map some).mapM id = some args := by
    induction args with
    | nil => rfl
    | cons h t ih =>
      rw [List.map_cons, List.mapM_cons, ih]
      rfl
  change (do
    let values ← (args.map some).mapM id
    pure ("[" ++ String.intercalate ", " values ++ "]")) = _
  rw [mapped]
  rfl

theorem orderedArguments (args : List String) (typ : String) :
    render (some args) (.printed typ) =
      "[" ++ String.intercalate ", " args ++ "]" ++ typ := by
  simp [render, typeList_project, printType]

theorem nilArgumentList (typ : String) : render none (.printed typ) = "<nil>" ++ typ := rfl

theorem nilTypeInterface (args : Option (List String)) :
    render args .absent = (typeListString (args.map (List.map some))).getD "<nil>" ++ "%!s(<nil>)" := rfl

theorem typedNilType (args : Option (List String)) :
    render args .typedNil = (typeListString (args.map (List.map some))).getD "<nil>" ++ "<nil>" := rfl

end GoLean.Go.Types.InstanceString
