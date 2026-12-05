import GoDiff.Math.Bits.Tuple
import GoLean.Go.Types.ExprString

open GoLean.Go.Types.ExprString

private def fixture (tag i j k : Int) : Expr :=
  let x : Expr := .text s!"x{i}"
  let y : Expr := .text s!"x{j}"
  let z : Expr := .text s!"x{k}"
  let number : Expr := .text (toString i)
  let int : Expr := .text "int"
  let sig (params results : List (String × Expr)) : Expr := .signature params results
  match tag with
  | 0 => x
  | 1 => number
  | 2 => .ellipsis (some int)
  | 3 => .functionLiteral (.unary "func" (sig [("", int)] []))
  | 4 => .composite (.array none int) false
  | 5 => .composite (.array none int) true
  | 6 => .paren (.binary "+" x y)
  | 7 => .selector x s!"x{j}"
  | 8 => .index x [y]
  | 9 => .index x [y,z]
  | 10 => .slice x none (some y) none
  | 11 => .slice x (some y) (some z) (some (some number))
  | 12 => .assertion x int
  | 13 => .call x [y,z] true
  | 14 => .unary "*" x
  | 15 => .unary "!" x
  | 16 => .binary "<<" x y
  | 17 => .array (some number) int
  | 18 => .fields "struct" [(s!"x{i} ", int), (s!"x{j} ", .text "string")]
  | 19 => .unary "func" (sig [(s!"x{i} ", int)] [("", .text "string")])
  | 20 => .unary "func" (sig [("", int)] [(s!"x{i} ", .text "string"), (s!"x{j} ", int)])
  | 21 => .fields "interface" [(s!"x{i}", sig [] [("", int)]), ("", z)]
  | 22 => .mapType x (.array none y)
  | 23 => .channel 0 x
  | 24 => .channel 1 x
  | 25 => .channel 2 x
  | 26 => .fallback "<nil>"
  | _ => .fallback "*ast.BadExpr"

def main : IO Unit := runTuple fun row => do
  let [tag, i, j, k] := row | throw (IO.userError "expected expression fixture")
  return exprString 24 (fixture tag i j k)
