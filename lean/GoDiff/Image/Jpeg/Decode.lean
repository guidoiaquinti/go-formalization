import GoDiff.Math.Bits.Tuple
import GoLean.Image.Jpeg.Decode

open GoLean.Image.Jpeg

private def hex (data : List Nat) : String :=
  let digits := "0123456789abcdef".toList.toArray
  String.ofList (data.flatMap fun byte => [digits[byte/16]!, digits[byte%16]!])

def main : IO Unit := runTuple fun row => do
  let config :: data := row | throw (IO.userError "expected JPEG bytes")
  let data := data.map Int.toNat
  let result := if config == 1 then decoderDecode data true else decode data
  return match result with
  | .error code => s!"error:{code}"
  | .ok none => "config"
  | .ok (some img) =>
    s!"{img.model}:{img.width}:{img.height}:{img.ratio}:{String.intercalate ":" (img.planes.map hex)}"
