import GoLean.Net.Url.Lexical
import GoLean.Net.Url.Unescape
import GoLean.Net.Netip.ParseAddress
import GoLean.Net.Netip.RenderErrors

namespace GoLean.Net.Url

inductive ParseHostError where
  | literal
  | bracket
  | port (raw : URLBytes)
  | escaping (fault : UnescapeError)
  | address (message : GoLean.Net.Netip.ParseBytes)

private def lastIndex (raw : URLBytes) (byte : BitVec 8) : Option Nat :=
  (raw.reverse.findIdx? (· == byte)).map fun index => raw.length - index - 1

private def zoneIndex (raw : URLBytes) : Option Nat :=
  let rec loop (offset : Nat) : URLBytes → Option Nat
    | 37 :: 50 :: 53 :: _ => some offset
    | _ :: rest => loop (offset + 1) rest
    | [] => none
  loop 0 raw

private def decodeHost (raw : URLBytes) (mode : Encoding) : Except ParseHostError URLBytes :=
  (unescape raw mode).mapError ParseHostError.escaping

private def parseLiteral (host : URLBytes) : Except ParseHostError URLBytes := do
  let some closing := lastIndex host 93 | .error .bracket
  let rawPort := host.drop (closing + 1)
  if !validOptionalPort rawPort then .error (.port rawPort)
  else
    let port ← decodeHost rawPort encodeHost
    let inside := (host.drop 1).take (closing - 1)
    let hostname ← match zoneIndex inside with
      | none => decodeHost inside encodeHost
      | some zone => do
        let address ← decodeHost (inside.take zone) encodeHost
        let zone ← decodeHost (inside.drop zone) encodeZone
        pure (address ++ zone)
    match GoLean.Net.Netip.parseAddr (hostname.map BitVec.toNat) with
    | .error fault => .error (.address (GoLean.Net.Netip.renderAddrError fault.input (fault.reason.toUTF8.data.toList.map UInt8.toNat) fault.atBytes))
    | .ok (.v4 _) => .error .literal
    | .ok (.v6 _ _) => .ok (91 :: hostname ++ 93 :: port)

/-- Go 1.27.0 src/net/url/url.go:549–638. The setting models whether
    urlstrictcolons is enabled. Metric increments are outside this model. -/
def parseHost (strictColons : Bool) (scheme host : URLBytes) : Except ParseHostError URLBytes :=
  match lastIndex host 91 with
  | some 0 => parseLiteral host
  | some (_ + 1) => .error .literal
  | none =>
    let first := host.findIdx? (· == 58)
    let strictScheme := scheme == [104, 116, 116, 112] || scheme == [104, 116, 116, 112, 115]
    let colon := if strictColons && strictScheme then first else lastIndex host 58
    match colon with
    | some i =>
      let port := host.drop i
      if validOptionalPort port then decodeHost host encodeHost else .error (.port port)
    | none => decodeHost host encodeHost

theorem parseHost_missingBracket (setting : Bool) (scheme : URLBytes) :
    parseHost setting scheme [91, 58, 58] = .error .bracket := rfl

theorem parseHost_strictColons :
    parseHost true [104, 116, 116, 112] [97, 58, 49, 44, 98, 58, 50] =
      .error (.port [58, 49, 44, 98, 58, 50]) := rfl

theorem parseHost_permissiveColons :
    parseHost false [104, 116, 116, 112] [97, 58, 49, 44, 98, 58, 50] =
      .ok [97, 58, 49, 44, 98, 58, 50] := rfl

theorem parseHost_zone (setting : Bool) (scheme : URLBytes) :
    parseHost setting scheme [91, 58, 58, 49, 37, 50, 53, 101, 110, 48, 93] =
      .ok [91, 58, 58, 49, 37, 101, 110, 48, 93] := rfl

end GoLean.Net.Url
