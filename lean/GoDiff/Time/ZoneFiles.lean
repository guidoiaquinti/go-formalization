import GoLean.Time.ZoneFiles
import GoDiff.Math.Bits.Tuple

open GoLean.Time

private def errorName : ZoneFileError → String
  | .absent => "ENOENT"
  | .badDescriptor => "EBADF"
  | .badOffset => "EINVAL"
  | .shortRead => "short read"
  | .tooLarge => "size"

def main : IO Unit := runTuple fun row => do
  let [mode, present, size, initial, offset, requested] := row |
    throw (IO.userError "expected mode, existence, size, initial offset, offset and request")
  let size := size.toNat
  let requested := requested.toNat
  let present := present != 0
  if mode == 1 then
    match readFile present size with
    | .error e => return errorName e
    | .ok count => return (count.map toString).getD "nil"
  let opened := openZoneFile present
  let openedText := match opened with
    | .error e => errorName e
    | .ok _ => "read-only"
  let current := if present then some initial.toNat else none
  let ordinary := match readZoneFile size current requested with
    | .error e => errorName e
    | .ok (count, next) => s!"{count}:{next}"
  let (next, count, err) := preadn size current offset requested
  let positioned := s!"{(next.map toString).getD "-"}:{count}:{(err.map errorName).getD "ok"}"
  let closed := match readZoneFile size (closeZoneFile current) 1 with
    | .error e => errorName e
    | .ok _ => "open"
  return s!"{openedText}|{ordinary}|{positioned}|{closed}"
