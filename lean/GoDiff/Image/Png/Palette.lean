import GoDiff.Math.Bits.Tuple
import GoLean.Image.Png.Palette

open GoLean.Image.Png

private def render (bytes : List Nat) : String := String.intercalate "," (bytes.map toString)

private def colors (palette : List Color) : List Nat :=
  palette.flatMap (fun (r,g,b,a) => [r,g,b,a])

private def input (tag data : List Nat) (count : Nat) (corrupt : Bool) : List Nat :=
  let crc := chunkCRC (tag ++ data)
  (data ++ be32 (if corrupt then crc ^^^ 1 else crc) ++ [42]).take count

def main : IO Unit := runTuple fun row => do
  let [cb, depth, plen, tlen, capacity, seed, corrupt, size, mode, fast] := row
    | throw (IO.userError "expected PNG palette case")
  let data := fun length => (List.range length).map (fun i => (seed.toNat + i) % 256)
  let (pErr, pUsed, p) := parsePLTE cb depth.toNat plen.toNat
    (input [80,76,84,69] (data plen.toNat) capacity.toNat (corrupt == 1))
  let (tErr, tUsed, t) := parseTRNS cb tlen.toNat
    (input [116,82,78,83] (data tlen.toNat) capacity.toNat (corrupt == 1))
    {palette := [(1,2,3,255),(4,5,6,255)]}
  let palette := (List.range size.toNat).map fun i =>
    (i % 256, (i+1) % 256, (i+2) % 256, if mode == 1 && i % 2 == 0 then seed.toNat else 255)
  let (status, output) := writePLTEAndTRNS palette
  let opacity := imageOpaque (if fast < 0 then none else some (fast == 1))
    (palette.map fun (_,_,_,a) => a * 257)
  return s!"{pErr}|{pUsed}|{render (colors p.palette)}|{tErr}|{tUsed}|{render (colors t.palette)}|{render t.transparent}|{t.useTransparent}|{status}|{render output.bytes}|{opacity}"
