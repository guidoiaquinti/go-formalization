import GoDiff.Math.Bits.Tuple
import GoLean.Internal.Coverage.EncodeMetaEmit

open GoLean.Internal.Coverage.EncodeMeta

private def builderCommands (state : Builder) : List Int → Builder
  | name :: file :: literal :: line :: statements :: rest =>
    let symbol := fun n : Int => if n = 0 then [] else [65+n.toNat]
    let desc : Descriptor :=
      ⟨symbol name, symbol file, [[line.toNat, 1, line.toNat + 1, 2, statements.toNat]], literal != 0⟩
    builderCommands (addFunc state desc).1 rest
  | _ => state

private def wire (data : List Nat) : String := ":" ++ String.intercalate "," (data.map toString)

def main : IO Unit := runTuple fun row => do
  let fail :: commands := row | throw (IO.userError "expected seek reply and functions")
  let some builder := newBuilder [112] [113] [109]
    | throw (IO.userError "invalid builder setup")
  let result := emit (builderCommands builder commands) (fail != 0)
  return s!"{result.failed},{result.offset}{wire result.checksum} {wire result.bytes}"
