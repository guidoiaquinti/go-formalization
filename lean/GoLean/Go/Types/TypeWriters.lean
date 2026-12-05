namespace GoLean.Go.Types.TypeWriters

inductive Shape where
  | basic (name : String)
  | named (pkg : Nat) (name : String)
  | pointer (child : Shape)
  | slice (child : Shape)
  | array (length : Nat) (child : Shape)
  | mapping (key value : Shape)
  | channel (dir : Nat) (child : Shape)
  | structure (fields : List (String × String × Shape))
  | signature (params results : List (String × Shape)) (variadic : Bool)

private def namedPrefix (mode pkg : Nat) : String :=
  if mode == 2 || (mode == 3 && pkg == 0) then ""
  else if mode == 1 then (if pkg == 0 then "host." else "dep.")
  else if mode == 4 then (if pkg == 0 then "H." else "D.")
  else if pkg == 0 then "probe/host." else "probe/dep."

private def namePart (name : String) : String :=
  if name.isEmpty then "" else name ++ " "

/-- Ordinary bounded type rendering with stable named leaves. -/
def render (mode : Nat) : Nat → Shape → String
  | 0, _ => ""
  | fuel+1, shape =>
    let text := render mode fuel
    match shape with
    | .basic name => name
    | .named pkg name => namedPrefix mode pkg ++ name
    | .pointer child => "*" ++ text child
    | .slice child => "[]" ++ text child
    | .array count child => "[" ++ toString count ++ "]" ++ text child
    | .mapping key value => "map[" ++ text key ++ "]" ++ text value
    | .channel 1 child => "chan<- " ++ text child
    | .channel 2 child => "<-chan " ++ text child
    | .channel _ child =>
      "chan " ++ (match child with | .channel 2 _ => "(" ++ text child ++ ")" | _ => text child)
    | .structure fields => "struct{" ++ String.intercalate "; "
        (fields.map fun (name,tag,child) =>
          namePart name ++ text child ++ if tag.isEmpty then "" else " " ++ tag) ++ "}"
    | .signature params results variadic =>
      let parameterText := params.zipIdx.map fun ((name,t),i) =>
        namePart name ++ (if variadic && i+1 == params.length then "..." else "") ++ text t
      let suffix := match results with
        | [] => ""
        | [("", t)] => " " ++ text t
        | xs => " (" ++ String.intercalate ", " (xs.map fun (name,t) => namePart name ++ text t) ++ ")"
      "func(" ++ String.intercalate ", " parameterText ++ ")" ++ suffix

def typeString (mode : Nat) (shape : Shape) : String := render mode 64 shape
def writeType (initial : String) (mode : Nat) (shape : Shape) : String :=
  initial ++ typeString mode shape

def writeSignature (initial : String) (mode : Nat) (params results : List (String × Shape))
    (variadic : Bool) : String :=
  let rendered := render mode 64 (.signature params results variadic)
  initial ++ String.ofList (rendered.toList.drop 4)

theorem typeString_named :
    typeString 0 (.pointer (.named 1 "N")) = "*probe/dep.N" := rfl
theorem writeType_prefilled :
    writeType ">" 1 (.mapping (.basic "string") (.named 1 "N")) = ">map[string]dep.N" := rfl
theorem writeSignature_variadic :
    writeSignature ">" 2 [("v",.named 1 "N")] [("",.basic "bool")] true =
      ">(v ...N) bool" := rfl

end GoLean.Go.Types.TypeWriters
