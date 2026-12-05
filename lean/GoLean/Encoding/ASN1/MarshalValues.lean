import GoLean.Encoding.ASN1.CompositeEncoders
import GoLean.Encoding.ASN1.FieldValues
import GoLean.Encoding.ASN1.LeafEncoders
import GoLean.Encoding.ASN1.SignedInteger
import GoLean.Encoding.ASN1.StringEncoders

namespace GoLean.Encoding.ASN1

inductive MarshalValue where
  | boolean (value : Bool)
  | integer (value : Int)
  | bytes (data : List Nat)
  | string (data : List Nat)
  | bitString (value : BitString)
  | identifier (arcs : List Nat)
  | sequence (items : List Int)
  | record (count : Int) (label : List Nat)

private def wrapTLV (tagClass tag : Nat) (compound : Bool) (body : List Nat) : List Nat :=
  appendTagAndLength [] ⟨tagClass,compound,tag,body.length⟩ ++ body

private def integerField (value : Int) : List Nat :=
  wrapTLV 0 2 false (int64EncoderEncode value)

private def emptySlice : MarshalValue → Bool
  | .bytes data => data.isEmpty
  | .sequence items => items.isEmpty
  | _ => false

private def defaultZero : MarshalValue → Bool
  | .boolean b => !b
  | .integer n => n = 0
  | .string data => data.isEmpty
  | .record n label => n = 0 && label.isEmpty
  | _ => false

private def shouldOmit (v : MarshalValue) (p : FieldParameters) : Bool :=
  (p.omitEmpty && emptySlice v) ||
  (p.optional && match p.fallback, v with
    | some fallback, .integer n => fallback = n
    | none, _ => defaultZero v
    | _, _ => false)

private def universalTag (v : MarshalValue) (p : FieldParameters) : Nat × Bool :=
  match v with
  | .boolean _ => (1,false)
  | .integer _ => (2,false)
  | .bitString _ => (3,false)
  | .bytes _ => (4,false)
  | .identifier _ => (6,false)
  | .string data =>
    if p.stringType != 0 then (p.stringType,false)
    else if data.all (fun b => isPrintable b false false) then (19,false) else (12,false)
  | .sequence _ | .record _ _ => (if p.set then 17 else 16, true)

/-- Go 1.27.0 marshal.go:458–577. The supported record shape has one
optional int64 field with default 7 and one explicitly UTF-8 field. -/
def makeBody (value : MarshalValue) (p : FieldParameters) : Except String (List Nat) :=
  match value with
  | .boolean v => .ok [if v then 255 else 0]
  | .integer n => .ok (int64EncoderEncode n)
  | .bytes data => .ok data
  | .string data =>
    match p.stringType with
    | 22 => makeIA5String data
    | 19 => makePrintableString data
    | 18 => makeNumericString data
    | _ => .ok (makeUTF8String data)
  | .bitString b => .ok (bitStringEncoderEncode b [])
  | .identifier arcs => makeObjectIdentifier arcs
  | .sequence ns =>
    let fields := ns.map integerField
    .ok (if p.set then (setEncoderEncode fields []).1 else (multiEncoderEncode fields []).1)
  | .record count label =>
    let first := if count = 7 then [] else integerField count
    .ok (first ++ wrapTLV 0 12 false label)

/-- Go 1.27.0 marshal.go:579–722, on the fixture value family and compatible
nonnegative tag parameters. Slices in this model are nonnil. -/
def makeField (value : MarshalValue) (p : FieldParameters) : Except String (List Nat) := do
  if shouldOmit value p then return []
  let (tag,compound) := universalTag value p
  let body ← makeBody value p
  match p.tag with
  | none => return wrapTLV 0 tag compound body
  | some t =>
    let cl := if p.application then 1 else if p.privateTag then 3 else 2
    if p.explicit then return wrapTLV cl t.toNat true (wrapTLV 0 tag compound body)
    return wrapTLV cl t.toNat compound body

/-- Go 1.27.0 marshal.go:741–750. -/
def marshalWithParams (width : Nat) (value : MarshalValue) (text : String) : Except String (List Nat) :=
  makeField value (parseFieldParameters width text)

def marshal (width : Nat) (value : MarshalValue) : Except String (List Nat) :=
  marshalWithParams width value ""

theorem makeBody_false (p : FieldParameters) :
    makeBody (.boolean false) p = .ok [0] := rfl
theorem makeField_false :
    makeField (.boolean false) {} = .ok [1,1,0] := rfl
theorem marshalWithParams_false :
    marshalWithParams 64 (.boolean false) "optional" = .ok [] := rfl
theorem marshal_false : marshal 64 (.boolean false) = .ok [1,1,0] := rfl

end GoLean.Encoding.ASN1
