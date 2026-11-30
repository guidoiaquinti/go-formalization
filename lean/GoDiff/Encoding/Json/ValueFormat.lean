import GoDiff.Math.Bits.Tuple
import GoLean.Encoding.Json.ValueFormat

open GoLean.Encoding.Json

def main : IO Unit := runTuple fun row => do
  let [entry, first, second, result] := row | throw (IO.userError "expected entry, first, second, result")
  let first := match first with
    | 1 => [ComposeOptions.Source.bools 2049]
    | 2 => [.bools 2049, .bools 4096]
    | 3 => [.bools 4097]
    | _ => []
  let second := match second with
    | 1 => [ComposeOptions.Source.bools 2049]
    | 2 => [.bools 2048]
    | 3 => [.bools 4096]
    | _ => []
  let write := fun (opts : ComposeOptions.Options) (bytes : List Nat) => do
    if result == 2 then throw "write error"
    if result == 0 then return bytes
    return [if flagsGet opts.flags 2048 then 1 else 0, if flagsGet opts.flags 4096 then 1 else 0,
      if flagsGet opts.flags 16 then 1 else 0, opts.indent.length]
  let formatted := if entry == 0 then formatTextValue first second [42] write
    else formatPublicValue first [42] write
  return match formatted with
    | .error err => err
    | .ok (out, changed) => toString changed ++ "|" ++ String.intercalate " " (out.map toString)
