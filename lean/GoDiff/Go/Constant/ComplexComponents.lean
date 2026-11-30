import GoLean.Go.Constant.ComplexComponents
import GoDiff.Math.Bits.Tuple

open GoLean.Go.Constant

private def value (tag : Int) (id : Int) : ComponentValue :=
  match tag with
  | 0 => .unknown
  | 1 => .scalar .int64 id
  | 2 => .scalar .bigInt id
  | 3 => .scalar .rat id
  | 4 => .scalar .float id
  | 5 => .complex (.scalar .bigInt id) (.complex (.scalar .rat id) (.scalar .float id))
  | 6 => .scalar .bool id
  | 7 => .scalar .string id
  | 9 => .scalar .string 0
  | _ => .absent

private def kindCode : ComponentKind → Nat
  | .int64 => 1 | .bigInt => 2 | .rat => 3 | .float => 4 | .bool => 6 | .string => 7

private def render : ComponentValue → String
  | .unknown => "u"
  | .absent => "nil"
  | .scalar .string 0 => "typedNilString"
  | .scalar kind id => s!"{kindCode kind}:{id}"
  | .complex re im => "(" ++ render re ++ "," ++ render im ++ ")"

private def result (value : Option ComponentValue) : String :=
  (value.map render).getD "panic"

def main : IO Unit := runTuple fun fields => do
  let [tagA, tagB, x, y] := fields | throw (IO.userError "expected two tags and two identity tokens")
  let a := value tagA x
  let b := value tagB y
  return String.intercalate "|" [
    toString (componentOrder a), result (makeComplexValue a b), result (makeImagValue a),
    result (realValue a), result (imagValue a), render (toComplexValue a)]
