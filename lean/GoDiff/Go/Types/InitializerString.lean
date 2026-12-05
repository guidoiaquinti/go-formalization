import GoDiff.Math.Bits.Tuple
import GoLean.Go.Types.InitializerString

open GoLean.Go.Types.ExprString
open GoLean.Go.Types.InitializerString

private def fixture (tag i j : Int) : Expr :=
  let x : Expr := .text s!"x{i}"
  let y : Expr := .text s!"x{j}"
  let integer : Expr := .text "int"
  match tag with
  | 0 => .text "根"
  | 1 => .text (toString i)
  | 2 => .binary "+" x y
  | 3 => .paren (.binary "/" x y)
  | 4 => .selector x "Field"
  | 5 => .index x [y]
  | 6 => .slice x none (some y) none
  | 7 => .call (.text "f") [x,y] true
  | 8 => .composite (.array none integer) true
  | 9 => .assertion x integer
  | 10 => .fallback "<nil>"
  | 11 => .fallback "*ast.BadExpr"
  | 12 => .call (.text "makePair") [] false
  | _ => .paren (.binary "+" (.text "X") (.text "Y"))

private def decodeNames : Nat → List Int → IO (List (Option Bytes))
  | 0, [] => pure []
  | n+1, len :: raw => do
    if len = -1 then
      return none :: (← decodeNames n raw)
    if len < 0 || raw.length < len.toNat then throw (IO.userError "bad name length")
    return some ((raw.take len.toNat).map Int.toNat) :: (← decodeNames n (raw.drop len.toNat))
  | _, _ => throw (IO.userError "incomplete variable name list")

def main : IO Unit := runTuple fun row => do
  let (receiver, rhs) ← match row with
    | [-1] => pure (none, Expr.fallback "<nil>")
    | tag :: i :: j :: count :: raw => pure (some (← decodeNames count.toNat raw), fixture tag i j)
    | _ => throw (IO.userError "expected initializer fields")
  return match render receiver 24 rhs with
  | .error () => "panic"
  | .ok bytes => String.intercalate "," (bytes.map toString)
