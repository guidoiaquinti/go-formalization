import GoDiff.Math.Bits.Tuple
import GoLean.Internal.Saferio.ReadData

private def responses : List Int → List GoLean.Internal.Saferio.ReadResponse
  | count :: status :: rest => (count.toNat, status.toNat) :: responses rest
  | _ => []

def main : IO Unit := runTuple fun row => do
  let atMode :: width :: count :: offset :: script := row
    | throw (IO.userError "expected read mode, width, count, offset and script")
  let result := if atMode == 1 then
    GoLean.Internal.Saferio.readDataAt width.toNat count.toNat offset (responses script)
    else GoLean.Internal.Saferio.readData width.toNat count.toNat (responses script)
  return String.intercalate " " (toString result.status :: toString result.length ::
    (result.calls.flatMap fun (size, off) => [toString size, toString off]))
