import GoLean.Encoding.Json.Pointer
import GoLean.Encoding.Json.Wire.StringRead
import GoLean.Strconv.QuoteString
import GoLean.Strings.ReplaceAll

namespace GoLean.Encoding.Json.LegacyTransforms

abbrev Bytes := List Nat

def ascii (text : String) : Bytes := text.toUTF8.data.toList.map UInt8.toNat

structure Cause where
  tag : Nat := 0
  message : Bytes := []
  deriving DecidableEq, Inhabited

inductive SyntacticInput where
  | plain (cause : Cause)
  | typedNil
  | node (offset : Int) (cause : Cause)

inductive LegacyError where
  | plain (cause : Cause)
  | typedNil (tag : String)
  | v2Syntax (offset : Int) (cause : Cause)
  | syntaxError (offset : Int) (message : Bytes)
  | unsupportedType (typ : Nat)
  | unsupportedValue (message : Bytes)
  | invalidUnmarshal (typ : Nat)
  | marshaler (typ : Nat) (method : Bytes) (inner : LegacyError)
  | unmarshalType (value : Bytes) (typ : Nat) (offset : Int) (root field : Bytes)
      (inner : LegacyError)
  | panic

private def contains (s needle : Bytes) : Bool :=
  (List.range s.length).any fun k => needle.isPrefixOf (s.drop k)

private def trimExpecting (message : Bytes) : Bytes :=
  if contains message (ascii " in literal") then message
  else
    let first := (List.range message.length).find? fun k =>
      (ascii " (expecting").isPrefixOf (message.drop k)
    message.take (first.getD message.length)

private def replacements : List (Bytes × Bytes) :=
  [("object name","object key"),("at start of value","looking for beginning of value"),
   ("at start of string","looking for beginning of object key string"),
   ("after object value","after object key:value pair"),("in number","in numeric literal")].map
    fun (a,b) => (ascii a,ascii b)

private def replaceSyntax : Nat → Bytes → Bytes
  | 0, _ => []
  | _+1, [] => []
  | fuel+1, b :: bs =>
    match replacements.find? (fun p => p.1.isPrefixOf (b::bs)) with
    | none => b :: replaceSyntax fuel bs
    | some (source,replacement) => replacement ++ replaceSyntax fuel ((b::bs).drop source.length)

private def directCause (c : Cause) : LegacyError :=
  if c.tag == 9 then .plain ⟨1,c.message⟩
  else if c.tag == 10 then .panic
  else .plain c

/-- Go 1.27.0 encoding/json/v2_scanner.go:56. The optional second result
tracks mutation of a nonnil v2 syntactic error's cause. -/
def transformSyntacticError : SyntacticInput → LegacyError × Option Cause
  | .typedNil => (.typedNil "SyntaxError",none)
  | .plain c => (directCause c,none)
  | .node offset c =>
    if c.tag == 9 || c.tag == 10 then (directCause c,some c)
    else if c.tag == 0 then (.panic,some c)
    else
      let c := if c.tag == 2 then ⟨11,ascii "unexpected end of JSON input"⟩ else c
      (.syntaxError offset (replaceSyntax c.message.length (trimExpecting c.message)),some c)

structure Semantic where
  typ : Nat
  offset : Int
  kind : Nat
  raw : Bytes
  pointer : Bytes
  cause : Cause

inductive Input where
  | delegated (err : SyntacticInput)
  | semantic (err : Option Semantic)
  | marshaler (typ : Nat) (method : Bytes) (err : SyntacticInput)
  | nilMarshaler

structure Output where
  result : LegacyError
  modified : Option Cause := none
  raw : Option Bytes := none
  newMarshalerInner : Option LegacyError := none

private def quoted (s : Bytes) := GoLean.Strconv.QuoteString.quote s

private def goType (typ : Nat) : Bytes := ascii
  ((#["","string","int16","*json.transformProbe","float32","uint","complex128"] : Array String)[typ]!)

private def trimHead (pre input : Bytes) : Bytes :=
  if pre.isPrefixOf input then input.drop pre.length else input

/-- Go 1.27.0 encoding/json/v2_inject.go:32. Reflect types are represented
by the observed dynamic type tag in this model. -/
def transformMarshalError : Input → Output
  | .semantic none => ⟨.typedNil "UnsupportedValueError",none,none,none⟩
  | .semantic (some e) =>
    let result := if e.cause.tag == 0 then .unsupportedType e.typ
      else
        let printed := if e.cause.tag == 9 then ascii "jsontext: write error: " ++ e.cause.message
                       else e.cause.message
        let text := if e.cause.tag == 3 && e.typ != 0 then e.cause.message ++ ascii " via " ++ goType e.typ
                    else printed
        if e.cause.tag == 10 then .panic
        else .unsupportedValue (trimHead (ascii "unsupported value: ") text)
    ⟨result,some e.cause,some e.raw,none⟩
  | .marshaler typ method err =>
    let (result,post) := transformSyntacticError err
    ⟨.marshaler typ method result,post,none,some result⟩
  | .nilMarshaler => ⟨.typedNil "MarshalerError",none,none,none⟩
  | .delegated err =>
    let (result,post) := transformSyntacticError err
    ⟨result,post,none,none⟩

private def jsonKind : Nat → Bytes
  | 110 => ascii "null"
  | 34 => ascii "string"
  | 48 => ascii "number"
  | 102 | 116 => ascii "bool"
  | 91 | 93 => ascii "array"
  | 123 | 125 => ascii "object"
  | _ => []

/-- Go 1.27.0 encoding/json/v2_inject.go:66. The root name is already the
name reflected after one pointer dereference. Numeric kinds 2, 4 and 5
represent signed, float and unsigned targets in the modeled catalog. -/
def transformUnmarshalError (root : Bytes) : Input → Output
  | .semantic none => ⟨.typedNil "UnmarshalTypeError",none,none,none⟩
  | .semantic (some e) =>
    if e.cause.tag == 4 then ⟨.invalidUnmarshal e.typ,some e.cause,some e.raw,none⟩
    else if e.cause.tag == 5 then
      let message := ascii "json: unknown field " ++ quoted (Pointer.lastToken e.pointer)
      ⟨.plain ⟨1,message⟩,some e.cause,some e.raw,none⟩
    else
      let numeric := !e.raw.isEmpty && [7,8].contains e.cause.tag && [2,4,5].contains e.typ
      let cause := if numeric || e.cause.tag == 6 then {} else e.cause
      let raw := if numeric && e.kind == 34 then (Wire.StringRead.unquoteMayCopy e.raw false).1 else e.raw
      let before := if numeric then ascii "number" else jsonKind e.kind
      let value := if e.raw.isEmpty then before else before ++ [32] ++ raw
      let field := GoLean.Strings.replaceAll (trimHead [47] e.pointer) [47] [46]
      let parent := if e.pointer.isEmpty then [] else root
      let result := .unmarshalType value e.typ e.offset parent field
        (transformSyntacticError (.plain cause)).1
      ⟨result,some cause,some raw,none⟩
  | .marshaler typ method err =>
    let result :=
      match err with
      | .typedNil => .typedNil "SyntacticError"
      | .plain c => .plain c
      | .node offset c => .v2Syntax offset c
    ⟨.marshaler typ method result,none,none,some result⟩
  | .nilMarshaler => ⟨.typedNil "MarshalerError",none,none,none⟩
  | .delegated err =>
    let (result,post) := transformSyntacticError err
    ⟨result,post,none,none⟩

structure Hooks where
  marshal : Input → Output
  unmarshal : Bytes → Input → Output
  newMarshalerError : Nat → LegacyError → Bytes → LegacyError
  newRawNumber : Unit → Bytes
  rawNumberOf : Bytes → Bytes

/-- Go 1.27.0 encoding/json/v2_inject.go:21. Number representations are
observed as bytes; independent addressable storage is checked directly in Go. -/
def inject : Hooks :=
  ⟨transformMarshalError,transformUnmarshalError,
   fun typ err source => .marshaler typ source err, fun _ => [], id⟩

theorem transformSyntacticError_typedNil :
    (transformSyntacticError .typedNil).1 = .typedNil "SyntaxError" := rfl

theorem transformMarshalError_nilSemantic :
    (transformMarshalError (.semantic none)).result = .typedNil "UnsupportedValueError" := rfl

theorem transformUnmarshalError_nilSemantic (root : Bytes) :
    (transformUnmarshalError root (.semantic none)).result = .typedNil "UnmarshalTypeError" := rfl

theorem inject_numbers (raw : Bytes) :
    inject.newRawNumber () = [] ∧ inject.rawNumberOf raw = raw := ⟨rfl,rfl⟩

end GoLean.Encoding.Json.LegacyTransforms
