import GoLean.Encoding.Json.LegacyTransforms
import GoDiff.Math.Bits.Tuple

open GoLean.Encoding.Json.LegacyTransforms

private def messages : Array String := #[
  "", "plain", "object name at start of value (expecting delimiters)",
  "at start of string (expecting quote) in literal after object value",
  "unsupported value: bad", "(expecting suffix)", "in number in number",
  "invalid 😀 after object value", "object nameobject name (expecting a",
  "unsupported value: unsupported value: NaN", "after object value at start of value",
  "in literal (expecting a) and (expecting b)"]

private def data : Array String := #["","0","-9.37","\"-3.4\"","\"\\u0032\"","\"x\"","\"\\uD800\"",
                                     "null","true","[]","{}","\"a\\n\"","\"bad","x"]

private def pointers : Array String := #["","/","/outer/name","/X~1Y~0Z","/a//0","/items/10","/🙂/水","/a.b/c"]

private def formatBytes (s : Bytes) : String := String.intercalate "," (s.map toString)

private def viewCause (cause : Cause) : String :=
  s!"{cause.tag}:{formatBytes cause.message}"

private def cause (tag word : Nat) : Cause :=
  let message := match tag with
    | 0 | 10 => ""
    | 2 => "unexpected EOF"
    | 3 => "encountered a cycle"
    | 4 => "value must be passed as a non-nil pointer reference"
    | 5 => "unknown object member name"
    | 6 => "cannot derive concrete type for nil interface with finite type set"
    | 7 => "invalid syntax"
    | 8 => "value out of range"
    | _ => messages[word]!
  ⟨tag,ascii message⟩

private def render : LegacyError → String
  | .plain err => "plain:" ++ viewCause err
  | .typedNil tag => "nil:" ++ tag
  | .syntaxError offset text => s!"syntax:{offset}:{formatBytes text}"
  | .v2Syntax offset cause => s!"syntaxV2:{offset}:{viewCause cause}"
  | .unsupportedType typ => s!"type:{typ}"
  | .unsupportedValue text => s!"value:{formatBytes text}"
  | .invalidUnmarshal typ => s!"invalid:{typ}"
  | .marshaler typ method err => s!"marshaler:{typ}:{formatBytes method}:" ++ render err
  | .unmarshalType value typ pos root field err =>
    s!"unmarshal:{formatBytes value}:{typ}:{pos}:{formatBytes root}:{formatBytes field}:" ++ render err
  | .panic => "panic"

private def renderOutput (out : Output) : String :=
  if (render out.result).endsWith "panic" then "panic"
  else String.intercalate "|" [render out.result, out.modified.map viewCause |>.getD "-",
    out.raw.map formatBytes |>.getD "-", out.newMarshalerInner.map render |>.getD "-"]

def main : IO Unit := runTuple fun row => do
  let [op, shape, tag, msg, typ, offset, kind, raw, pointer, root] := row |
    throw (IO.userError "expected legacy transform")
  let c := cause tag.toNat msg.toNat
  let err := match shape.toNat with
    | 1 | 5 => SyntacticInput.node offset c
    | 2 | 6 => SyntacticInput.typedNil
    | _ => SyntacticInput.plain c
  let name := if msg % 2 == 0 then ascii "MarshalJSON" else []
  let input := match shape.toNat with
    | 3 => Input.semantic (some ⟨typ.toNat,offset,kind.toNat,
        ascii data[raw.toNat]!, ascii pointers[pointer.toNat]!,c⟩)
    | 4 => Input.semantic none
    | 5 | 6 | 7 => Input.marshaler typ.toNat name err
    | 8 => Input.nilMarshaler
    | _ => Input.delegated err
  if op == 3 then
    let raw := ascii data[raw.toNat]!
    let sample := Input.semantic (some ⟨typ.toNat,offset,kind.toNat,[],[],{}⟩)
    let wrap := inject.newMarshalerError typ.toNat (.plain c) name
    return String.intercalate "|" [render (inject.marshal sample).result,
      render (inject.unmarshal [] sample).result,render wrap,
      formatBytes (inject.newRawNumber ()),formatBytes (inject.rawNumberOf raw)]
  else if op == 0 then
    let (value,post) := transformSyntacticError err
    return renderOutput ⟨value,post,none,none⟩
  else if op == 1 then
    return renderOutput (transformMarshalError input)
  else
    return renderOutput (transformUnmarshalError (if root == 1 || root == 2 then ascii "transformProbe" else []) input)
