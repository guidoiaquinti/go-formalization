import GoLean.Time.RFC3339Decode
import GoLean.Time.DurationParse

namespace GoLean.Time

inductive RFC3339Error where
  | jsonEnvelope
  | parse (bytes : Octets)

structure RFC3339Observation where
  time : LocatedTime
  offset : Int

abbrev RFC3339Result := Except RFC3339Error RFC3339Observation

def parseStrictRFC3339 (width : Nat) (raw : Octets) (localTag : Nat) (offset : Int → Int)
    (fallback : Octets → RFC3339Result) : RFC3339Result :=
  match parseRFC3339 width raw localTag offset with
  | some (time,zone) => .ok ⟨time,zone⟩
  | none => fallback raw

private def zeroObservation : RFC3339Observation := ⟨⟨⟨0,0⟩,0⟩,0⟩

def timeUnmarshalText (raw : Octets) (parser : Octets → RFC3339Result) :
    RFC3339Observation × Option RFC3339Error :=
  match parser raw with
  | .ok result => (result,none)
  | .error err => (zeroObservation,some err)

def timeUnmarshalJSON (initial : RFC3339Observation) (raw : Octets)
    (parser : Octets → RFC3339Result) : RFC3339Observation × Option RFC3339Error :=
  if raw == asciiText "null" then (initial,none)
  else if raw.length < 2 || raw.head? != some 34 || raw.getLast? != some 34 then
    (initial,some .jsonEnvelope)
  else timeUnmarshalText (raw.drop 1 |>.take (raw.length-2)) parser

theorem parseStrictRFC3339_empty (width loc : Nat) (offset : Int → Int) (fallback : Octets → RFC3339Result) :
    parseStrictRFC3339 width [] loc offset fallback = fallback [] := rfl

theorem timeUnmarshalText_failure (raw : Octets) (err : RFC3339Error) :
    (timeUnmarshalText raw (fun _ => .error err)).1.time.words.ext = 0 := rfl

theorem timeUnmarshalJSON_null (initial : RFC3339Observation) (parser : Octets → RFC3339Result) :
    timeUnmarshalJSON initial (asciiText "null") parser = (initial,none) := rfl

end GoLean.Time
