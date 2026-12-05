import GoDiff.Math.Bits.Tuple
import GoLean.Cmd.Link.Internal.Ld.Modes

open GoLean.Cmd.Link.Internal.Ld.Modes

private def str (bytes : List Int) : String :=
  String.fromUTF8! (ByteArray.mk (bytes.map (UInt8.ofNat ∘ Int.toNat)).toArray)

private def render (bytes : List Nat) : String :=
  "[" ++ String.intercalate "," (bytes.map toString) ++ "]"

def main : IO Unit := runTuple fun row => do
  let build :: link :: osLength :: archLength :: rest := row | throw (IO.userError "expected linker mode fixture")
  let os := str (rest.take osLength.toNat)
  let rest := rest.drop osLength.toNat
  let arch := str (rest.take archLength.toNat)
  let input := (rest.drop archLength.toNat).map Int.toNat
  let b := buildModeSet build.toNat input os arch
  let l := linkModeSet link.toNat input
  return s!"{buildModeString build.toNat}|{linkModeString link.toNat}|{b.1}:{render b.2}|{l.1}:{render l.2}"
