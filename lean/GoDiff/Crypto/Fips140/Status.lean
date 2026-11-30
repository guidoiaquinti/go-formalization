import GoLean.Crypto.Fips140.Status
import GoDiff.Math.Bits.Tuple

open GoLean.Crypto.Fips140.Status

private def bit (b : Bool) : String := if b then "1" else "0"

private def describeEnabled : Except String Bool → String
  | .ok value => bit value
  | .error issue => issue

def main : IO Unit := runTuple fun row => do
  let [setting, hashType, marker, verified, os, arch] := row.map Int.toNat
    | throw (IO.userError "expected FIPS status row")
  let choice := #["", "off", "on", "only", "debug"][setting]!
  let .ok state := mode choice | throw (IO.userError "unsupported mode fixture")
  let os := #["darwin", "linux"][os]!
  let arch := #["arm64", "amd64"][arch]!
  return String.intercalate "|" [bit state.enabled, describeEnabled (enabled state (verified == 1)),
    bit (enforced state false), bit (onlyEnforced state false), moduleName, version none,
    internalVersion none, (supported os arch false false false).getD "",
    bit (approvedHash hashType), bit (approvedRandomReader (marker == 1)), bit (isDefaultReader (marker == 1))]
