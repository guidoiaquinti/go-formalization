import GoDiff.Math.Bits.Tuple
import GoLean.Cmd.Link.Internal.Ld.LinkPolicy

open GoLean.Cmd.Link.Internal.Ld.LinkPolicy

private def str (bytes : List Int) : String :=
  String.fromUTF8! (ByteArray.mk (bytes.map (UInt8.ofNat ∘ Int.toNat)).toArray)

def main : IO Unit := runTuple fun row => do
  let osLen :: build :: initial :: env :: mask :: data := row
    | throw (IO.userError "expected linker policy fixture")
  let os := str (data.take osLen.toNat)
  let arch := str (data.drop osLen.toNat)
  let bit := mask.toNat.testBit
  let c : Config := ⟨os, arch, build.toNat, bit 0, bit 1, bit 2, bit 3, bit 4, bit 5, bit 6, bit 7⟩
  let (chosen, fatal) := determineLinkMode c initial.toNat env.toNat
  return s!"{(mustLinkExternal c).getD ""}|{chosen}|{fatal.getD ""}"
