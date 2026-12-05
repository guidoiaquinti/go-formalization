import GoDiff.Math.Bits.Tuple
import GoLean.Fmt.ScanHex

open GoLean.Fmt

private def hex (data : List Nat) : String :=
  let digits := "0123456789abcdef".toList.toArray
  String.ofList (data.flatMap fun byte => [digits[byte/16]!, digits[byte%16]!])

private def stateFields (state : HexScan) : List String :=
  [toString state.consumed, hex state.input, toString state.eof]

def main : IO Unit := runTuple fun row => do
  let limit :: retain :: bytes := row
    | throw (IO.userError "expected fmt hexadecimal scan input")
  let state : HexScan := ⟨bytes.map Int.toNat, limit.toNat, 0, false⟩
  let (tag, byte, next) := ssHexByte state
  let (status, token, after) := ssHexString state (if retain != 0 then [58] else [])
  let first := [toString tag, toString (byte.getD 0), toString byte.isSome] ++ stateFields next
  let second := [toString status, hex token] ++ stateFields after
  return String.intercalate "," first ++ "|" ++ String.intercalate "," second
