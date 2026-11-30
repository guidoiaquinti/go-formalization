import GoLean.Time.ZoneLoader
import GoDiff.Math.Bits.Tuple

open GoLean.Time

private def result : ZoneDecision → String
  | .utc => "utc"
  | .local => "local"
  | .invalid => "invalid"
  | .unknown => "unknown"
  | .malformed => "malformed"
  | .ioError => "io"
  | .embeddedError => "embedded"
  | .zone offset => s!"zone:{offset}"

private def attempt (code : Int) (offset : Int) (embedded := false) : ZoneAttempt :=
  if code == 1 then .malformed
  else if code == 2 then if embedded then .embeddedError else .ioError
  else if code == 3 then .zone offset
  else .missing

def main : IO Unit := runTuple fun row => do
  let mode :: env :: first :: second :: embedded :: shipped :: nameBytes := row |
    throw (IO.userError "expected loader mode, source outcomes and name")
  if mode == 2 then
    let incoming := if embedded == 0 then none else some embedded.toNat
    return toString ((registerLoadFromEmbeddedTZData (some 17) incoming).getD 0)
  let sources := [attempt first 202, attempt second 303]
  let inBinary := attempt embedded 404 true
  let root := if shipped != 0 then .zone 0 else .missing
  if mode == 0 then
    return result (loadLocation sources inBinary root)
  return result (loadLocationPublic (nameBytes.map Int.toNat) (attempt env 101) sources inBinary root)
