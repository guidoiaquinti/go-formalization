import GoDiff.Math.Bits.Tuple
import GoLean.Encoding.Json.JoinOptions

open GoLean.Encoding.Json

private def render (options : ComposeOptions.Options) (bit : Nat) (value : String) :=
  if flagsHas options.flags ((1 : BitVec 64) <<< bit) then value else "-"

private def source : Int → ComposeOptions.Source
  | 1 => .bools 524288
  | 2 => .bools 524289
  | 3 => .indent [32]
  | 4 => .indent [9]
  | 5 => .indentPrefix [32]
  | 6 => .bools 2048
  | 7 => .structure (joinOptions [.bools 524289, .indent [9]]).state
  | _ => .missing

def main : IO Unit := runTuple fun row => do
  let _ :: codes := row | throw (IO.userError "expected options")
  let some options := (joinOptions (codes.map source)).state
    | throw (IO.userError "missing options")
  let det := render options 19 (toString (flagsGet options.flags 524288))
  let multi := render options 11 (toString (flagsGet options.flags 2048))
  let indent := render options 14 (toString (options.indent.head?.getD 0))
  let pfx := render options 15 (toString (options.prefixBytes.head?.getD 0))
  return s!"{det} {multi} {indent} {pfx}"
