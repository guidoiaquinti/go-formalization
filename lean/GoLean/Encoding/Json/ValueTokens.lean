import GoLean.Encoding.Json.Wire.StringRead
import GoLean.Encoding.Json.Wire.Lexical
import GoLean.Strconv.IntegerFormat

namespace GoLean.Encoding.Json.ValueTokens

open GoLean.Encoding.Json.Wire
open GoLean.Encoding.Json.Wire.StringRead (Issue reformatString unquoteMayCopy)

abbrev Bytes := List Nat

private def ascii (s : String) : Bytes := s.toUTF8.data.toList.map UInt8.toNat

/-- Go 1.27.0 encoding/json/jsontext/token.go:667–698. -/
def normalize (k : Nat) : Nat :=
  if [110,102,116,34,123,125,91,93].contains k then k
  else if k == 45 || (48 ≤ k && k ≤ 57) then 48 else 0

/-- Go 1.27.0 encoding/json/jsontext/token.go:643–665. -/
def kindString : Nat → Bytes
  | 0 => ascii "invalid"
  | 110 => ascii "null"
  | 102 => ascii "false"
  | 116 => ascii "true"
  | 34 => ascii "string"
  | 48 => ascii "number"
  | 123 => [123]
  | 125 => [125]
  | 91 => [91]
  | 93 => [93]
  | k => ascii "<invalid jsontext.Kind: " ++ quoteRune [k] ++ [62]

structure Value where
  backing : Option Bytes
  length : Nat
  deriving DecidableEq

private def visible (v : Value) : Option Bytes := v.backing.map (·.take v.length)

/-- Go 1.27.0 encoding/json/jsontext/value.go:69–71. -/
def valueClone (v : Value) : Option Bytes := visible v

/-- Go 1.27.0 encoding/json/jsontext/value.go:74–80. -/
def valueString (v : Value) : Bytes := (visible v).getD (ascii "null")

/-- Go 1.27.0 encoding/json/jsontext/value.go:234–240.
The Boolean records that the returned slice is a view of the receiver. -/
def valueMarshalJSON (v : Value) : Bytes × Bool :=
  match visible v with
  | none => (ascii "null", false)
  | some bytes => (bytes, true)

structure ValueWrite where
  output : Option Bytes
  old : Option Bytes
  reused : Bool
  deriving DecidableEq

/-- Go 1.27.0 encoding/json/jsontext/value.go:244–251. Source bytes are
observed before writing, so this also models overlapping source slices. -/
def valueUnmarshalJSON (receiver : Option Value) (src : Bytes) : Except String ValueWrite :=
  match receiver with
  | none => .error "jsontext.Value: UnmarshalJSON on nil pointer"
  | some v =>
    let old := v.backing.getD []
    let fits := src.length ≤ old.length
    let output := if v.backing.isNone && src.isEmpty then none else some src
    .ok ⟨output, if fits then v.backing.map (fun _ => src ++ old.drop src.length) else v.backing,
      !v.backing.isNone && fits⟩

/-- Go 1.27.0 encoding/json/jsontext/value.go:255–260. -/
def valueKind (v : Value) : Nat :=
  let bytes := (visible v).getD []
  ((bytes.drop (consumeWhitespace bytes)).head?).map normalize |>.getD 0

structure Raw where
  bytes : Bytes
  global : Nat
  valid : Bool := true
  deriving DecidableEq

structure Token where
  raw : Option Raw := none
  text : Bytes := []
  word : BitVec 64 := 0
  deriving DecidableEq

private def globalToken (tag : Nat) (raw : String) : Token :=
  { raw := some ⟨ascii raw, tag, true⟩ }

/-- Go 1.27.0 encoding/json/jsontext/token.go:130–139. -/
def boolToken (b : Bool) : Token := if b then globalToken 3 "true" else globalToken 2 "false"

/-- Go 1.27.0 encoding/json/jsontext/token.go:143–148. -/
def stringToken (input : Bytes) : Token :=
  if input.isEmpty then globalToken 8 "\"\"" else { text := input }

/-- Go 1.27.0 encoding/json/jsontext/token.go:190–195. -/
def intToken (word : BitVec 64) : Token :=
  if word == 0 then globalToken 9 "0" else { text := [105], word }

/-- Go 1.27.0 encoding/json/jsontext/token.go:198–203. -/
def uintToken (word : BitVec 64) : Token :=
  if word == 0 then globalToken 9 "0" else { text := [117], word }

private def invalidated : Bytes :=
  ascii "invalid jsontext.Token; it has been voided by a subsequent json.Decoder call"

/-- Go 1.27.0 encoding/json/jsontext/token.go:603–616. -/
def tokenKind (t : Token) : Except Bytes Nat :=
  match t.raw with
  | some r => if !r.valid then .error invalidated else .ok (normalize (r.bytes.head?.getD 0))
  | none => .ok (if t.word != 0 then 48 else if !t.text.isEmpty then 34 else 0)

private def invalidKind (t : Token) : Bytes :=
  match tokenKind t with
  | .ok k => ascii "invalid JSON token kind: " ++ kindString k
  | .error issue => issue

/-- Go 1.27.0 encoding/json/jsontext/token.go:244–253. -/
def tokenBool (t : Token) : Except Bytes Bool :=
  match t.raw with
  | some r =>
    if r.global == 3 then .ok true
    else if r.global == 2 then .ok false else .error (invalidKind t)
  | none => .error (invalidKind t)

/-- Go 1.27.0 encoding/json/jsontext/token.go:209–240.
The Boolean distinguishes a fresh raw buffer from reuse of a global. -/
def tokenClone (t : Token) : Except Bytes (Token × Bool) :=
  match t.raw with
  | some r =>
    if r.global ≥ 1 && r.global ≤ 7 then .ok (t, false)
    else if !r.valid then .error invalidated
    else .ok ({ raw := some {r with global := 0} }, true)
  | none => .ok (t, false)

/-- Go 1.27.0 encoding/json/jsontext/token.go:289–319.
The two return values distinguish exact strings from byte-backed text.
Typed float inputs are outside the current projection. -/
def tokenStringParts (t : Token) : Except Bytes (Bytes × Option Bytes) :=
  match t.raw with
  | some r =>
    if !r.valid then .error invalidated
    else if r.bytes.head? == some 34 then
      let (out, _) := unquoteMayCopy r.bytes (consumeSimpleString r.bytes == r.bytes.length)
      .ok ([], some out)
    else .ok ([], some r.bytes)
  | none =>
    if t.word == 0 && !t.text.isEmpty then .ok (t.text, none)
    else if t.word != 0 && t.text.head? == some 105 then
      .ok ((GoLean.Strconv.integerFormatInt t.word 10).getD [], none)
    else if t.word != 0 && t.text.head? == some 117 then
      .ok ((GoLean.Strconv.integerFormatUint t.word 10).getD [], none)
    else .ok (ascii "<invalid jsontext.Token>", none)

/-- Go 1.27.0 encoding/json/jsontext/token.go:278–288. -/
def tokenString (t : Token) : Except Bytes Bytes :=
  (tokenStringParts t).map fun (text, raw) =>
    match raw with
    | some bytes@(_ :: _) => bytes
    | _ => text

/-- Go 1.27.0 encoding/json/jsontext/token.go:257–275. -/
def tokenAppendString (t : Token) (dst : Bytes) (html js allow preserve : Bool) :
    Except Bytes (Bytes × Issue) :=
  match t.raw with
  | some r =>
    if r.bytes.head? != some 34 then .error (invalidKind t)
    else if consumeSimpleString r.bytes == r.bytes.length then .ok (dst ++ r.bytes, .ok)
    else
      let (out, _, issue) := reformatString dst r.bytes html js allow preserve
      .ok (out, issue)
  | none =>
    if !t.text.isEmpty && t.word == 0 then
      let (out, issue) := QuotedText.appendQuote dst t.text html js allow
      .ok (out, if issue then .utf8 else .ok)
    else .error (invalidKind t)

def globalByTag (tag : Nat) : Token :=
  match tag with
  | 1 => globalToken 1 "null"
  | 2 => boolToken false
  | 3 => boolToken true
  | 4 => globalToken 4 "{"
  | 5 => globalToken 5 "}"
  | 6 => globalToken 6 "["
  | 7 => globalToken 7 "]"
  | 8 => stringToken []
  | _ => uintToken 0

theorem normalize_signed : normalize 45 = 48 := rfl
theorem kindString_number : kindString 48 = ascii "number" := rfl
theorem valueClone_nil : valueClone ⟨none,0⟩ = none := rfl
theorem valueString_nil : valueString ⟨none,0⟩ = ascii "null" := rfl
theorem valueMarshalJSON_nil : valueMarshalJSON ⟨none,0⟩ = (ascii "null",false) := rfl

theorem valueUnmarshalJSON_nil (src : Bytes) :
    valueUnmarshalJSON none src = .error "jsontext.Value: UnmarshalJSON on nil pointer" := rfl

theorem valueKind_trims : valueKind ⟨some [32,9,10,93],4⟩ = 93 := rfl
theorem boolToken_true : (boolToken true).raw.map Raw.global = some 3 := rfl
theorem stringToken_empty : (stringToken []).raw.map Raw.global = some 8 := rfl
theorem intToken_zero : (intToken 0).raw.map Raw.global = some 9 := rfl
theorem uintToken_zero : (uintToken 0).raw.map Raw.global = some 9 := rfl

theorem tokenKind_int : tokenKind (intToken 0xfffffffffffffffe) = .ok 48 := rfl

theorem tokenBool_true : tokenBool (boolToken true) = .ok true := rfl

theorem tokenClone_exact (t : Token) (h : t.raw = none) :
    tokenClone t = .ok (t, false) := by simp [tokenClone, h]

theorem tokenString_zeroValue : tokenString {} = .ok (ascii "<invalid jsontext.Token>") := rfl

theorem tokenStringParts_exact (t : Token) (r : t.raw = none)
    (z : t.word = 0) (h : t.text ≠ []) :
    tokenStringParts t = .ok (t.text, none) := by simp [tokenStringParts, r, z, h]

theorem tokenAppendString_empty (dst : Bytes) (html js allow preserve : Bool) :
    tokenAppendString (stringToken []) dst html js allow preserve = .ok (dst ++ [34,34], .ok) := rfl

end GoLean.Encoding.Json.ValueTokens
