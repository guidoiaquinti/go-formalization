import GoDiff.Math.Bits.Tuple
import GoLean.Compiler.SyntaxExprShape

open GoLean.Compiler.SyntaxExprShape

private def build (tags : Array Int) : Nat → Nat → ExprShape
  | 0, _ => .absent
  | fuel+1, id =>
    let tag := tags[id - 1]?.getD 0
    if tag == 0 then .absent
    else if tag ≤ 7 then .atom id .value
    else if tag ≤ 14 then .atom id .type
    else if tag ≤ 19 then .atom id .other
    else
      let left := build tags fuel (2*id)
      let right := build tags fuel (2*id+1)
      match tag.toNat with
      | 20 => .paren id left
      | 21 => .operation id .mul left right
      | 22 => .operation id .tilde left right
      | 23 => .operation id .other left right
      | 24 => .index id left right
      | 25 => .list id none
      | 26 => .list id (some ([], 2))
      | 27 => .list id (some ([exprID left, exprID right], 4))
      | 28 => .typedNil 1028 .paren
      | 29 => .typedNil 1029 .operation
      | 30 => .typedNil 1030 .index
      | 31 => .typedNil 1031 .list
      | 32 => .typedNil 1032 .value
      | 33 => .typedNil 1033 .type
      | _ => .absent

private def describeList : Option (Option (List Nat × Nat)) → String
  | none => "panic"
  | some none => "nil"
  | some (some (ids, cap)) => s!"{cap}:" ++ String.intercalate "," (ids.map toString)

def main : IO Unit := runTuple fun tags => do
  let x := build tags.toArray tags.length 1
  let describe (out : Option String) := out.getD "panic"
  return String.intercalate "|" [describe ((unparen x).map toString), describeList (unpackListExpr x),
    describe ((isTypeElem x).map toString), describe ((isValue x).map toString)]
