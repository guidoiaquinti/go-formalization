import GoLean.Time.RFC3339Unmarshal
import GoDiff.Math.Bits.Tuple

open GoLean.Time

private def wireError : RFC3339Error → String
  | .jsonEnvelope => "json"
  | .parse raw => "parse:" ++ String.intercalate "," (raw.map toString)

private def wire (r : RFC3339Observation × Option RFC3339Error) : String :=
  let t := r.1.time
  s!"{t.words.wall.toNat},{t.words.ext.toNat},{t.loc},{r.1.offset}:{r.2.map wireError |>.getD "ok"}"

def main : IO Unit := runTuple fun row => do
  let width :: mode :: localOffset :: wireBytes := row | throw (IO.userError "expected JSON mode, location and RFC 3339 bytes")
  let raw := wireBytes.map Int.toNat
  let layout := asciiText "2006-01-02T15:04:05Z07:00"
  let parser := fun s => parseStrictRFC3339 width.toNat s 2 (fun _ => localOffset) fun rejected =>
    .error (.parse (parseErrorText layout rejected (asciiText "2006") [] []))
  let initial : RFC3339Observation := ⟨⟨⟨123456789,62135596800⟩,0⟩,0⟩
  let json := if mode == 0 then 34 :: raw ++ [34]
    else if mode == 1 then asciiText "null"
    else if mode == 2 then asciiText "42"
    else if mode == 3 then [34] else []
  let text := timeUnmarshalText raw parser
  let strict := match parser raw with
    | .ok result => (result,none)
    | .error err => (⟨⟨⟨0,0⟩,0⟩,0⟩,some err)
  return s!"{wire strict}|{wire text}|{wire (timeUnmarshalJSON initial json parser)}"
