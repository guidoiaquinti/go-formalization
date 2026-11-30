import GoLean.Crypto.Internal.FipsCache
import GoDiff.Math.Bits.Tuple

open GoLean.Crypto.Internal.FipsCache

private def valueWire (value : Option Nat) : String := (value.map toString).getD "-"

private def entriesWire (entries : Entries) : String :=
  String.intercalate "," (entries.toList.map valueWire)

private def walk (entries : Entries) : List Int → Option (List String)
  | [] => some []
  | op :: key :: verify :: choice :: newValue :: rest => do
    let key := key.toNat
    if op == 0 then
      let next := evict entries key
      let tail ← walk next rest
      return ("evict:" ++ entriesWire next) :: tail
    else
      let check := if verify == 0 then Check.reject else if verify == 1 then .accept else .throws
      let create := if choice == 1 then NewValue.failure else if choice == 2 then .throws else .success newValue.toNat
      let result := get entries key check create
      let tail ← walk result.entries rest
      return (s!"{result.status}:{result.value}:{valueWire result.checked}:{result.calledNew}:{entriesWire result.entries}") :: tail
  | _ => none

def main : IO Unit := runTuple fun row => do
  let some result := walk (Array.replicate 4 none) row | throw (IO.userError "invalid cache commands")
  return String.intercalate "|" result
