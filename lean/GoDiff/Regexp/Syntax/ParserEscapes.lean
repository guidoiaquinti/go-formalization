import GoLean.Regexp.Syntax.ParserEscapes
import GoDiff.Math.Bits.Tuple

open GoLean.Regexp.Syntax
open GoLean.Regexp.Syntax.ParserEscapes

private def encode (input : List Nat) : String := String.intercalate "," (input.map toString)

private def encodePairs (pairs : List RuneRange) : String :=
  encode (pairs.flatMap (fun (a, b) => [a, b]))

private def issueText (issue : Issue) : String := s!"error:{issue.1}:{encode issue.2}"

private def describeEscape : Except Issue (Nat × Bytes) → String
  | .error issue => issueText issue
  | .ok (rune, rest) => s!"{rune}:{encode rest}"

private def describeGroup (s : ClassStore) (tmp : List RuneRange) : String :=
  s!"{encodePairs s.visible}/{encodePairs s.backing}/{encodePairs tmp}/{if s.shared then 1 else 0}"

private def describeMatch : Match → String
  | none => "-"
  | some (s, tmp, rest) => describeGroup s tmp ++ ":" ++ encode rest

def main : IO Unit := runTuple fun row => do
  let flags :: count :: wholeLength :: raw := row.map Int.toNat
    | throw (IO.userError "expected parser escape row")
  let s := raw.drop wholeLength
  let whole := raw.take wholeLength
  let dst : ClassStore := ⟨[(243,253),(270,275)].take (count % 3), [(243,253),(270,275),(500,503)], true⟩
  let tmp := [(200,201), (0,9)]
  let fold := flags.testBit 0
  let perl := flags.testBit 1
  let negate := flags.testBit 2
  let (appended, scratch) := appendGroup dst tmp ⟨negate, [(65,67),(97,99)]⟩ fold
  return String.intercalate "|" [
    describeEscape (parseEscape (92 :: s)), describeEscape (parseClassChar s whole),
    describeMatch (parsePerlClassEscape s dst tmp fold perl),
    match parseNamedClass s dst tmp fold with
      | .ok result => describeMatch result
      | .error issue => issueText issue,
    describeGroup appended scratch]
