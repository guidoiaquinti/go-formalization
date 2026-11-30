import GoLean.Encoding.Json.TextOptions
import GoDiff.Math.Bits.Tuple

open GoLean.Encoding.Json
open GoLean.Encoding.Json.TextOptions

private def wire (bytes : List Nat) : String :=
  String.intercalate "," (bytes.map toString)

private def optionWire (result : Except (List Nat) ComposeOptions.Source) : String :=
  match result with
  | .error panic => s!"panic:{wire panic}"
  | .ok option =>
    let tag := match option with
      | .indent _ => "indent"
      | .indentPrefix _ => "prefix"
      | _ => "unknown"
    match (ComposeOptions.join (some {}) [option]).state with
    | none => "bad state"
    | some joined =>
      s!"{tag}:{joined.flags.presence.toNat}:{joined.flags.values.toNat}:" ++
        s!"{wire joined.indent}:{wire joined.prefixBytes}"

def main : IO Unit := runTuple fun row => do
  let enabled :: raw := row | throw (IO.userError "expected JSON text option fixture")
  let flag := enabled != 0
  let bytes := raw.map Int.toNat
  let flags := [allowDuplicateNames, allowInvalidUTF8, escapeForHTML, escapeForJS,
    preserveRawStrings, canonicalizeRawInts, canonicalizeRawFloats, reorderRawObjects,
    spaceAfterColon, spaceAfterComma, multiline].map (fun set => toString (set flag))
  return String.intercalate "|" (flags ++ [optionWire (withIndent bytes), optionWire (withIndentPrefix bytes)])
