import GoLean.Encoding.ASN1.Metadata
import GoLean.Encoding.ASN1.TagLength
import GoLean.Strconv.ParseIntegers

namespace GoLean.Encoding.ASN1

structure FieldParameters where
  optional : Bool := false
  explicit : Bool := false
  application : Bool := false
  privateTag : Bool := false
  fallback : Option Int := none
  tag : Option Int := none
  stringType : Nat := 0
  timeType : Nat := 0
  set : Bool := false
  omitEmpty : Bool := false

private def ascii (s : String) : List Nat := s.toUTF8.data.toList.map UInt8.toNat

private def applyPart (wordWidth : Nat) (p : FieldParameters) (part : String) : FieldParameters :=
  match part with
  | "optional" => {p with optional := true}
  | "explicit" => {p with explicit := true, tag := some (p.tag.getD 0)}
  | "application" => {p with application := true, tag := some (p.tag.getD 0)}
  | "private" => {p with privateTag := true, tag := some (p.tag.getD 0)}
  | "set" => {p with set := true}
  | "omitempty" => {p with omitEmpty := true}
  | "generalized" => {p with timeType := 24}
  | "utc" => {p with timeType := 23}
  | "ia5" => {p with stringType := 22}
  | "printable" => {p with stringType := 19}
  | "numeric" => {p with stringType := 18}
  | "utf8" => {p with stringType := 12}
  | _ =>
    let bytes := ascii part
    if part.startsWith "default:" then
      let (value, status) := GoLean.Strconv.ParseIntegers.parseInt wordWidth (bytes.drop 8) 10 64
      if status = .ok then {p with fallback := some value} else p
    else if part.startsWith "tag:" then
      let (value, status) := GoLean.Strconv.ParseIntegers.atoi wordWidth (bytes.drop 4)
      if status = .ok then {p with tag := some value} else p
    else p

private def splitParts (current : List Char) : List Char → List String
  | [] => [String.ofList current.reverse]
  | ',' :: rest => String.ofList current.reverse :: splitParts [] rest
  | c :: rest => splitParts (c :: current) rest

/-- Go 1.27.0 common.go:94–148. -/
def parseFieldParameters (wordWidth : Nat) (input : String) : FieldParameters :=
  (splitParts [] input.toList).foldl (applyPart wordWidth) {}

/-- Go 1.27.0 asn1.go:1059–1070. Supported signed destinations are settable. -/
def setDefaultValue (kind bitWidth : Nat) (value : Int) (params : FieldParameters) : Bool × Int :=
  if !params.optional then (false,value)
  else
    let selected := if canHaveDefaultValue kind then
      (params.fallback.map fun n => (BitVec.ofInt bitWidth n).toInt).getD value
      else value
    (true,selected)

/-- Go 1.27.0 asn1.go:703–705. The comparison exercises small nonnegative
offsets and lengths whose sum fits native int. -/
def invalidLength (offset length sliceLength : Nat) : Bool := offset+length > sliceLength

/-- Go 1.27.0 marshal.go:450–456. -/
def stripTagAndLength (data : List Nat) : List Nat :=
  match parseTagAndLength data 0 with
  | .ok (_,offset) => data.drop offset
  | .error _ => data

private def components (data : List Nat) : Nat → Nat → Except String (List Nat)
  | 0, _ => .ok []
  | fuel+1, offset => do
    if offset ≥ data.length then return []
    let (value, next) ← parseBase128Int data offset
    return value :: (← components data fuel next)

/-- Go 1.27.0 asn1.go:251–285. Ordinary canonical components fit int32. -/
def parseObjectIdentifier (data : List Nat) : Except String (List Nat) := do
  if data.isEmpty then throw "zero length OBJECT IDENTIFIER"
  let (value,offset) ← parseBase128Int data 0
  let first := if value < 80 then value/40 else 2
  let second := if value < 80 then value%40 else value-80
  return first :: second :: (← components data data.length offset)

theorem parseFieldParameters_explicit :
    (parseFieldParameters 64 "explicit").tag = some 0 := rfl
theorem setDefaultValue_required (kind width : Nat) (value : Int) (p : FieldParameters) :
    setDefaultValue kind width value {p with optional := false} = (false,value) := rfl
theorem invalidLength_fits (offset length : Nat) : invalidLength offset length (offset+length) = false := by
  simp [invalidLength]
theorem stripTagAndLength_octet : stripTagAndLength [4,1,7] = [7] := rfl
theorem parseObjectIdentifier_boundary : parseObjectIdentifier [80] = .ok [2,0] := rfl

end GoLean.Encoding.ASN1
