import GoLean.Encoding.Json.StateEntryFlags
import GoDiff.Math.Bits.Tuple

open GoLean.Encoding.Json.StateEntryFlags

def main : IO Unit := runTuple fun row => do
  let [entry, kind] := row | throw (IO.userError "expected a packed state entry and token kind")
  let word ← wordInput 64 entry
  let next ← wordInput 8 kind
  return String.intercalate " " [
    toString (isArray word), toString (isActiveNamespace word), toString (isValidNamespace word),
    toString (entryLength word), toString (isObject word), toString (needObjectName word),
    toString (needObjectValue word), toString (needImplicitColon word),
    toString (needImplicitComma word next), toString (increment word).toNat,
    toString (decrement word).toNat, toString (disableNamespace word).toNat,
    toString (invalidateNamespace word).toNat
  ]
