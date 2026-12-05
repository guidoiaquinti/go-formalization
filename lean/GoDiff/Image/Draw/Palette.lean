import GoDiff.Math.Bits.Tuple
import GoLean.Image.Draw.Palette

open GoLean.Image GoLean.Image.Draw

private def fixedPalettes : Array (Array Color16) := #[
  #[(0,0,0,65535),(65535,65535,65535,65535)],
  #[(65535,0,0,65535),(0,65535,0,65535),(0,0,65535,65535),(65535,65535,65535,65535)],
  #[(0,0,0,0),(0,0,0,65535),(32768,32768,32768,32768),(65535,65535,65535,65535)],
  #[(0,0,0,65535),(0,0,0,65535),(32768,32768,32768,65535),(65535,65535,65535,65535)]]

private def source (seed i : Nat) (narrow : Bool) : Color16 :=
  let v := (seed + i*23017 + i*i*193 + seed/(i%7+1)) % 65536
  let a := if narrow then v/256*257 else v
  let part (weight : Nat) :=
    let c := (v*weight+i*541) % (a+1)
    if narrow then c/256*257 else c
  (part 7,part 11,part 19,a)

def main : IO Unit := runTuple fun row => do
  let [op,width,x,y,w,h,sx,sy,dither,kind,palette,seed] := row
    | throw (IO.userError "expected palette profile")
  let colors := fixedPalettes[palette.toNat]!
  let bounds : Rectangle := ⟨pt 0 0,pt 5 4⟩
  let dst := (List.range 20).toArray.map fun i => (i+seed.toNat)%colors.size
  let src := (List.range 20).toArray.map fun i => source seed.toNat (i+31) (kind == 1)
  let frame : PaletteFrame := ⟨src,dst,colors,5,width.toNat,bounds,bounds⟩
  let r : Rectangle := ⟨pt x y,pt (x+w) (y+h)⟩
  let sp := pt sx sy
  let result := if op = 0 then drawPaletted frame r sp (dither == 1)
    else floydSteinbergDraw frame r sp
  return String.ofList (result.toList.map fun i => Char.ofNat (48+i))
