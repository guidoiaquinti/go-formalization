import GoDiff.Math.Bits.Tuple
import GoLean.Image.Gif.Screen

open GoLean.Image.Gif

private def render (bytes : List Nat) : String := String.intercalate "," (bytes.map toString)

def main : IO Unit := runTuple fun row => do
  let fields :: raw := row | throw (IO.userError "expected table fields")
  let input := raw.map Int.toNat
  let (screen, status, remaining) := readHeaderAndScreenDescriptor input
  let (config, configStatus) := decodeConfig input
  let (palette, paletteStatus, paletteRest) := readColorTable fields.toNat (input.drop 13)
  let register := if registeredGIF input then configStatus else "unknown"
  return s!"{status}|{render screen.version}|{screen.width}|{screen.height}|{screen.background}|{render screen.colors}|{remaining.length}|{configStatus}|{config.width}|{config.height}|{render config.colors}|{register}|{paletteStatus}|{render palette}|{paletteRest.length}"
