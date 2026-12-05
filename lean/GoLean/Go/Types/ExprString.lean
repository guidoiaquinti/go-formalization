namespace GoLean.Go.Types.ExprString

/-- Finite AST observations for the expression writer. Declared field names
and token spellings are supplied directly by the AST. -/
inductive Expr where
  | text (value : String)
  | fallback (nodeType : String)
  | ellipsis (element : Option Expr)
  | functionLiteral (signature : Expr)
  | composite (ty : Expr) (nonempty : Bool)
  | paren (child : Expr)
  | selector (receiver : Expr) (name : String)
  | index (receiver : Expr) (indices : List Expr)
  | slice (receiver : Expr) (lo hi : Option Expr) (max : Option (Option Expr))
  | assertion (receiver ty : Expr)
  | call (callee : Expr) (arguments : List Expr) (variadic : Bool)
  | unary (op : String) (child : Expr)
  | binary (op : String) (lhs rhs : Expr)
  | array (length : Option Expr) (ty : Expr)
  | fields (kind : String) (fields : List (String × Expr))
  | signature (params results : List (String × Expr))
  | mapType (key value : Expr)
  | channel (direction : Nat) (element : Expr)

/-- Go 1.27.0 src/go/types/exprstring.go:18–235, with recursion bounded by
fuel. Field tags are omitted. Interface method signatures can be rendered
without the leading func by supplying the unprefixed field form. -/
def exprString : Nat → Expr → String
  | 0, _ => ""
  | fuel + 1, expr =>
    let write := exprString fuel
    let opt (child : Option Expr) := child.map write |>.getD ""
    let list (children : List Expr) := String.intercalate ", " (children.map write)
    let fields (separator : String) (children : List (String × Expr)) :=
      String.intercalate separator (children.map fun (name, ty) => name ++ write ty)
    match expr with
    | .text s => s
    | .fallback ty => "(ast: " ++ ty ++ ")"
    | .ellipsis ty => "..." ++ opt ty
    | .functionLiteral signature => "(" ++ write signature ++ " literal)"
    | .composite ty nonempty => write ty ++ (if nonempty then "{…}" else "{}")
    | .paren child => "(" ++ write child ++ ")"
    | .selector receiver name => write receiver ++ "." ++ name
    | .index receiver indices => write receiver ++ "[" ++ list indices ++ "]"
    | .slice receiver lo hi max =>
      write receiver ++ "[" ++ opt lo ++ ":" ++ opt hi ++
        (max.map (fun x => ":" ++ opt x) |>.getD "") ++ "]"
    | .assertion receiver ty => write receiver ++ ".(" ++ write ty ++ ")"
    | .call callee arguments variadic =>
      write callee ++ "(" ++ list arguments ++ (if variadic then "..." else "") ++ ")"
    | .unary op child => op ++ write child
    | .binary op lhs rhs => write lhs ++ " " ++ op ++ " " ++ write rhs
    | .array length ty => "[" ++ opt length ++ "]" ++ write ty
    | .fields kind children => kind ++ "{" ++ fields "; " children ++ "}"
    | .signature params results =>
      "(" ++ fields ", " params ++ ")" ++ match results with
        | [] => ""
        | [("", ty)] => " " ++ write ty
        | _ => " (" ++ fields ", " results ++ ")"
    | .mapType key value => "map[" ++ write key ++ "]" ++ write value
    | .channel direction element =>
      (if direction == 1 then "chan<- " else if direction == 2 then "<-chan " else "chan ") ++ write element

theorem exprString_composite (fuel : Nat) (ty : Expr) :
    exprString (fuel + 1) (.composite ty true) = exprString fuel ty ++ "{…}" := rfl
theorem exprString_call (fuel : Nat) (callee : Expr) (arguments : List Expr) :
    exprString (fuel + 1) (.call callee arguments true) =
      exprString fuel callee ++ "(" ++ String.intercalate ", " (arguments.map (exprString fuel)) ++ "..." ++ ")" := rfl

end GoLean.Go.Types.ExprString
