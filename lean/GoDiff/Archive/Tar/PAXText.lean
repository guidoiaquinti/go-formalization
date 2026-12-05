import GoDiff.Math.Bits.Tuple
import GoLean.Archive.Tar.PAXText

open GoLean.Archive.Tar

private def encoded (text : String) : String :=
  String.intercalate "." (text.toList.map (fun c => toString c.toNat))

private def takeString (n : Int) (xs : List Int) : String × List Int :=
  (String.ofList ((xs.take n.toNat).map (fun x => Char.ofNat x.toNat)), xs.drop n.toNat)

def main : IO Unit := runTuple fun row => do
  let secs :: nanos :: nt :: nk :: nv :: payload := row
    | throw (IO.userError "expected PAX text profile")
  let (timeText, payload) := takeString nt payload
  let (key, payload) := takeString nk payload
  let (value, payload) := takeString nv payload
  let record := String.ofList (payload.map (fun c => Char.ofNat c.toNat))
  let pTime := match parsePAXTime timeText with
    | none => "header"
    | some (s, n) => s!"{s}:{n}"
  let pRecord := match parsePAXRecord record with
    | none => "header:" ++ encoded record
    | some (k, v, r) => s!"{encoded k}:{encoded v}:{encoded r}"
  let fRecord := (formatPAXRecord key value).map encoded |>.getD "header"
  return s!"{pTime} | {formatPAXTime secs nanos.toNat} | {pRecord} | {fRecord} | {validPAXRecord key value}"
