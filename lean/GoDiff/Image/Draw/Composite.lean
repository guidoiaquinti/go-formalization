import GoDiff.Math.Bits.Tuple
import GoLean.Image.Draw.Composite

open GoLean.Image GoLean.Image.Draw

private def bounds : Rectangle := ⟨pt 0 0,pt 5 4⟩

private def makeColor (seed i : Nat) (narrow : Bool) : Color16 :=
  let value := (seed + i*23017 + i*i*193 + seed/(i%7+1)) % 65536
  let a := if narrow then value/256*257 else value
  let part (weight : Nat) :=
    let v := (value*weight+i*541) % (a+1)
    if narrow then v/256*257 else v
  (part 7,part 11,part 19,a)

def main : IO Unit := runTuple fun row => do
  let [op, width, x,y,w,h,sx,sy,mx,my,over,masked,same,narrow,seed,maskValue] := row
    | throw (IO.userError "expected composite profile")
  let dst := (List.range 20).toArray.map fun i => makeColor seed.toNat i (narrow == 1)
  let src := (List.range 20).toArray.map fun i => makeColor seed.toNat (i+31) false
  let mask := (List.range 20).toArray.map fun i =>
    if maskValue = 65536 then (seed.toNat + i*27183 + i*i*29) % 65536 else maskValue.toNat
  let images : CompositeImages := ⟨dst,src,mask,5,width.toNat,same == 1,narrow == 1,bounds,bounds,bounds⟩
  let r : Rectangle := ⟨pt x y,pt (x+w) (y+h)⟩
  let sp := pt sx sy
  let mp := pt mx my
  let result := if op = 0 then draw images r sp (over == 1)
    else if op = 1 then drawMask images r sp mp (over == 1) (masked == 1)
    else if op = 2 then opDraw (over == 1) images r sp
    else drawRGBA images r sp mp (over == 1) (masked == 1)
  let mut digest : UInt64 := 14695981039346656037
  for (r,g,b,a) in result do
    for channel in [r,g,b,a] do
      digest := (digest ^^^ channel.toUInt64) * 1099511628211
  let (r,g,b,a) := result[seed.toNat % 20]!
  return s!"{digest.toNat} {r},{g},{b},{a}"
