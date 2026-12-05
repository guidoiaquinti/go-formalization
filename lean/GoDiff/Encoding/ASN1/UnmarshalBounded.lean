import GoDiff.Math.Bits.Tuple
import GoLean.Encoding.ASN1.UnmarshalBounded

open GoLean.Encoding.ASN1

private def ints (xs : List Int) : String := String.intercalate "," (xs.map toString)

private def params : Int → String
  | 1 => "tag:3"
  | 2 => "application,tag:3"
  | 3 => "private,tag:3"
  | 4 => "explicit,tag:3"
  | 5 => "optional,default:23"
  | _ => ""

private def render (r : UnmarshalResult) : String :=
  let trailing := (r.rest.map fun xs => ints (xs.map Int.ofNat)).getD "-"
  s!"{r.error}:{ints r.value}:{trailing}"

def main : IO Unit := runTuple fun row => do
  let width :: code :: param :: offset :: dataLength :: tail := row
    | throw (IO.userError "expected bounded unmarshal input")
  let fieldCode := code % 3
  let kind := if fieldCode == 0 then DecodeKind.integer else if fieldCode == 1 then .boolean else .integers
  let initial : List Int := if fieldCode == 0 then [11] else if fieldCode == 1 then [1] else [11,12]
  let recipient := if code ≥ 3 then none else some kind
  let wrapperInitial := if code ≥ 3 then [] else initial
  let data := (tail.take dataLength.toNat).map Int.toNat
  let elements := (tail.drop dataLength.toNat).map Int.toNat
  let p := params param
  let f := parseField kind (List.replicate offset.toNat 0 ++ data) initial offset.toNat
    (parseFieldParameters width.toNat p)
  let fieldResult := s!"{f.error}:{f.offset}:{ints f.value}"
  let sequence := match parseSequenceOf elements with
    | .ok xs => "ok:" ++ ints xs
    | .error e => if e == "structural" then "structural:" else "syntax:"
  return s!"{render (unmarshal width.toNat recipient data wrapperInitial)} | {render (unmarshalWithParams width.toNat recipient data wrapperInitial p)} | {fieldResult} | {sequence}"
