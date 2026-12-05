import GoLean.Encoding.ASN1.FieldValues
import GoLean.Encoding.ASN1.SignedInteger

namespace GoLean.Encoding.ASN1

inductive DecodeKind where
  | integer | boolean | integers
  deriving BEq

private def integerField (data : List Nat) (offset : Nat) : Except String (Nat × List Nat) := do
  let (t, start) ← parseTagAndLength data offset
  if t.tagClass != 0 || t.compound || t.tag != 2 then throw "structural"
  if invalidLength start t.length data.length then throw "syntax"
  return (start + t.length, (data.drop start).take t.length)

private def scanIntegers (data : List Nat) : Nat → Nat → Except String (List (List Nat))
  | 0, _ => .ok []
  | fuel+1, offset => do
    if offset ≥ data.length then return []
    let (next, contents) ← integerField data offset
    return contents :: (← scanIntegers data fuel next)

/-- Go 1.27.0 asn1.go:633–688 for bounded SEQUENCE OF int64.
Checks element headers before decoding the contents. -/
def parseSequenceOf (data : List Nat) : Except String (List Int) := do
  let contents ← scanIntegers data data.length 0
  contents.mapM parseInt64

structure FieldResult where
  value : List Int
  offset : Nat
  error : String := "ok"

private def decodeBody (kind : DecodeKind) (contents : List Nat) : Except String (List Int) :=
  match kind with
  | .integer => (parseInt64 contents).map fun n => [n]
  | .boolean => (parseBool contents).map fun b => [if b then 1 else 0]
  | .integers => parseSequenceOf contents

private def defaultField (kind : DecodeKind) (initial : List Int) (p : FieldParameters)
    (start endOffset : Nat) (failed : String) : FieldResult :=
  if p.optional then
    let value := if kind == .integer then (p.fallback.map fun n => [n]).getD initial else initial
    ⟨value, start, "ok"⟩
  else ⟨initial, endOffset, failed⟩

private def unwrap (t : TLVHeader) (offset : Nat) (data : List Nat) (p : FieldParameters) :
    Except String (TLVHeader × Nat) :=
  if !p.explicit then .ok (t, offset)
  else if offset = data.length then .error "no child"
  else if t.tagClass != (if p.application then 1 else 2) ||
      (some (Int.ofNat t.tag)) != p.tag || (!t.compound && t.length != 0) then .error "mismatch"
  else if t.length = 0 then .error "zero"
  else parseTagAndLength data offset

/-- Go 1.27.0 asn1.go:710–1057 for shallow int64, bool and []int64 fields
with bounded headers and simple tags. Optional absence retains the old value
unless an integer default was supplied. -/
def parseField (kind : DecodeKind) (data : List Nat) (initial : List Int)
    (initOffset : Nat) (p : FieldParameters) : FieldResult :=
  if initOffset = data.length then defaultField kind initial p initOffset initOffset "syntax"
  else match parseTagAndLength data initOffset with
    | .error _ => ⟨initial, initOffset + 1, "syntax"⟩
    | .ok (outer, afterOuter) =>
      match unwrap outer afterOuter data p with
      | .error failure =>
        if failure == "mismatch" then defaultField kind initial p initOffset afterOuter "structural"
        else ⟨initial, afterOuter, "structural"⟩
      | .ok (t, start) =>
        let tag := if kind == .integer then 2 else if kind == .boolean then 1 else 16
        let expectClass := if p.explicit || p.tag.isNone then 0
          else if p.privateTag then 3 else if p.application then 1 else 2
        let expectTag : Int := if p.explicit || p.tag.isNone then tag else p.tag.getD 0
        if t.tagClass != expectClass || (Int.ofNat t.tag) != expectTag ||
            t.compound != (kind == .integers) then
          defaultField kind initial p initOffset start "structural"
        else if invalidLength start t.length data.length then ⟨initial, start, "syntax"⟩
        else
          let stop := start + t.length
          match decodeBody kind ((data.drop start).take t.length) with
          | .ok value => ⟨value, stop, "ok"⟩
          | .error failure => ⟨initial, stop, if failure == "structural" then "structural" else "syntax"⟩

structure UnmarshalResult where
  value : List Int
  rest : Option (List Nat)
  error : String

/-- Go 1.27.0 asn1.go:1172–1182. Absent type denotes an invalid recipient. -/
def unmarshalWithParams (width : Nat) (kind : Option DecodeKind) (data : List Nat)
    (initial : List Int) (params : String) : UnmarshalResult :=
  match kind with
  | none => ⟨initial, none, "recipient"⟩
  | some kind =>
    let result := parseField kind data initial 0 (parseFieldParameters width params)
    ⟨result.value, if result.error == "ok" then some (data.drop result.offset) else none, result.error⟩

/-- Go 1.27.0 asn1.go:1149–1151. -/
def unmarshal (width : Nat) (kind : Option DecodeKind) (data : List Nat)
    (initial : List Int) : UnmarshalResult :=
  unmarshalWithParams width kind data initial ""

theorem unmarshal_empty_params (width : Nat) (kind : Option DecodeKind)
    (data : List Nat) (initial : List Int) :
    unmarshal width kind data initial = unmarshalWithParams width kind data initial "" := rfl
theorem unmarshalWithParams_invalid (width : Nat) (data : List Nat) (initial : List Int) (p : String) :
    unmarshalWithParams width none data initial p = ⟨initial, none, "recipient"⟩ := rfl
theorem parseSequenceOf_empty : parseSequenceOf [] = .ok [] := rfl
theorem parseField_required_empty :
    (parseField .integer [] [11] 0 {}).error = "syntax" := rfl

end GoLean.Encoding.ASN1
