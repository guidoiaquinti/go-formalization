namespace GoLean.Go.Types.CompositeStrings

inductive Shape where
  | basic (name : String)
  | array (length : Nat) (element : Shape)
  | channel (direction : Nat) (element : Shape)
  | mapping (key element : Shape)
  | pointer (element : Shape)
  | slice (element : Shape)
  | structure (fields : List (String × Bool × String × Shape))
  | tuple (variables : List (String × Shape))

private def quoteTag (tag : String) : String :=
  "\"" ++ String.join (tag.toList.map fun c =>
    if c == '"' then "\\\"" else if c == '\\' then "\\\\"
    else if c == '\n' then "\\n" else if c == '\t' then "\\t"
    else String.singleton c) ++ "\""

/-- Default modifier-free TypeString rendering for bounded acyclic composites,
    with printable ASCII tags and the enumerated tab and line break escapes. -/
def render : Nat → Shape → String
  | 0, _ => ""
  | fuel+1, s =>
    match s with
    | .basic name => if name == "Pointer" then "unsafe.Pointer" else name
    | .array n t => "[" ++ toString n ++ "]" ++ render fuel t
    | .channel d t =>
      let child := render fuel t
      if d == 1 then "chan<- " ++ child
      else if d == 2 then "<-chan " ++ child
      else "chan " ++ match t with
        | .channel 2 _ => "(" ++ child ++ ")"
        | _ => child
    | .mapping k t => "map[" ++ render fuel k ++ "]" ++ render fuel t
    | .pointer t => "*" ++ render fuel t
    | .slice t => "[]" ++ render fuel t
    | .structure fields => "struct{" ++ String.intercalate "; " (fields.map fun (name, embedded, tag, t) =>
        (if embedded then "" else name ++ " ") ++ render fuel t ++
        (if tag.isEmpty then "" else " " ++ quoteTag tag)) ++ "}"
    | .tuple vars => "(" ++ String.intercalate ", " (vars.map fun (name,t) =>
        (if name.isEmpty then "" else name ++ " ") ++ render fuel t) ++ ")"

def arrayString (n : Nat) (t : Shape) := render 64 (.array n t)
def chanString (direction : Nat) (t : Shape) := render 64 (.channel direction t)
def mapString (key t : Shape) := render 64 (.mapping key t)
def pointerString (t : Shape) := render 64 (.pointer t)
def sliceString (t : Shape) := render 64 (.slice t)
def structString (fields : List (String × Bool × String × Shape)) := render 64 (.structure fields)
def tupleString (vars : List (String × Shape)) := render 64 (.tuple vars)

theorem arrayString_zero : arrayString 0 (.basic "int") = "[0]int" := rfl
theorem chanString_receive : chanString 0 (.channel 2 (.basic "int")) = "chan (<-chan int)" := rfl
theorem mapString_nested : mapString (.basic "string") (.slice (.basic "int")) = "map[string][]int" := rfl
theorem pointerString_unsafe : pointerString (.basic "Pointer") = "*unsafe.Pointer" := rfl
theorem sliceString_pointer : sliceString (.pointer (.basic "int")) = "[]*int" := rfl
theorem structString_tag : structString [("field",false,"a\"",.basic "int"), ("Other",false,"",.basic "bool")] = "struct{field int \"a\\\"\"; Other bool}" := rfl
theorem tupleString_names : tupleString [("value",.basic "int"),("",.basic "bool")] = "(value int, bool)" := rfl

end GoLean.Go.Types.CompositeStrings
