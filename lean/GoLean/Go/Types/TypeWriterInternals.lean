import GoLean.Go.Types.TypeWriters

namespace GoLean.Go.Types.TypeWriterInternals

open TypeWriters (Shape typeString)

def typeWriterTypeName (mode : Nat) (pkg : Option Nat) (name : String) : String :=
  match pkg with
  | none => name
  | some p => typeString mode (.named p name)

def typeWriterTypeList (mode : Nat) (types : List Shape) : String :=
  "[" ++ String.intercalate ", " (types.map (typeString mode)) ++ "]"

def typeWriterTuple (mode : Nat) (showNames variadic : Bool)
    (items : List (String × Shape)) : String :=
  let rendered := items.zipIdx.map fun ((name,t),i) =>
    (if showNames && !name.isEmpty then name ++ " " else "") ++
      (if variadic && i+1 == items.length then "..." else "") ++ typeString mode t
  "(" ++ String.intercalate ", " rendered ++ ")"

private def constraintText : Nat → String
  | 0 => "any"
  | 1 => "comparable"
  | _ => "interface{~int}"

private def renderGroups (name : String) (bound : Nat) : List (String × Nat) → String
  | [] => name ++ " " ++ constraintText bound
  | (nextName,nextBound) :: rest =>
    let before := if bound == nextBound then name else name ++ " " ++ constraintText bound
    before ++ ", " ++ renderGroups nextName nextBound rest

def typeWriterTParamList (params : List (String × Nat)) : String :=
  "[" ++ (match params with | [] => "" | (name,bound) :: rest => renderGroups name bound rest) ++ "]"

def typeWriterSignature (mode : Nat) (showNames : Bool) (tparams : List (String × Nat))
    (params results : List (String × Shape)) (variadic : Bool) : String :=
  (if tparams.isEmpty then "" else typeWriterTParamList tparams) ++
  typeWriterTuple mode showNames variadic params ++
  match results with
    | [] => ""
    | [("", t)] => " " ++ typeString mode t
    | _ => " " ++ typeWriterTuple mode showNames false results

theorem typeWriterTypeName_example : typeWriterTypeName 0 (some 1) "Alias" = "probe/dep.Alias" := rfl
theorem typeWriterTypeList_example : typeWriterTypeList 0 [.basic "int"] = "[int]" := rfl
theorem typeWriterTuple_example :
    typeWriterTuple 0 true true [("x",.basic "int")] = "(x ...int)" := rfl
theorem typeWriterTParamList_example :
    typeWriterTParamList [("T",0),("U",0),("V",1)] = "[T, U any, V comparable]" := rfl
theorem typeWriterSignature_example :
    typeWriterSignature 0 false [] [] [("result",.basic "int")] false = "() (int)" := rfl

end GoLean.Go.Types.TypeWriterInternals
