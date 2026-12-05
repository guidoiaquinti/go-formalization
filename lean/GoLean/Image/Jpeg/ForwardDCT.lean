import GoLean.Image.Jpeg.DCTMath

namespace GoLean.Image.Jpeg

private def rounded (x : Nat) (bits : Int) : BitVec 32 :=
  (c (BitVec.ofNat 64 x) bits).getD 0

/-- One forward lane, following the butterfly and rotation order in
Go 1.27.0 image/jpeg/dct.go:161–312. The column pass removes the sample bias;
the row pass rounds the fixed-point results to integer coefficients. -/
private def forwardLane (column : Bool) (x : Array (BitVec 32)) : Array (BitVec 32) :=
  let (x0,x7) := (x[0]! + x[7]!, x[0]! - x[7]!)
  let (x1,x6) := (x[1]! + x[6]!, x[1]! - x[6]!)
  let (x2,x5) := (x[2]! + x[5]!, x[2]! - x[5]!)
  let (x3,x4) := (x[3]! + x[4]!, x[3]! - x[4]!)
  let box := fun (a b : BitVec 32) (cosine sine : Nat) =>
    let bits := if column then 18 else 14
    let shift := if column then 0 else 14
    dctBox (a.sshiftRight shift) (b.sshiftRight shift) (rounded cosine bits) (rounded sine bits)
  let (x4,x7) := box x4 x7 958619196450722178 640528868967736374
  let (x5,x6) := box x5 x6 1130768441178740757 224923827593068887
  let (x0,x3) := (x0+x3,x0-x3)
  let (x1,x2) := (x1+x2,x1-x2)
  let (x2,x3) := box x2 x3 623956622067911264 1506364539328854985
  let (x0,x1) := (x0+x1,x0-x1)
  let (x4,x6) := (x4+x6,x4-x6)
  let (x7,x5) := (x7+x5,x7-x5)
  let shift : Nat := if column then 12 else 14
  let sqrtTwo := rounded 1630477228166597777 (Int.ofNat shift)
  let x5 := x5.sshiftRight shift * sqrtTwo
  let x6 := x6.sshiftRight shift * sqrtTwo
  let (x7,x4) := (x7+x4,x7-x4)
  if column then
    #[(x0-1024) <<< 18,x7,x2,x5,x1 <<< 18,x6,x3,x4]
  else
    #[x0,x7,x2,x5,x1,x6,x3,x4].map (fun v => (v + 131072).sshiftRight 18)

private def transformLanes (column : Bool) (block : Array (BitVec 32)) :=
  let index := fun lane j => if column then 8*j+lane else 8*lane+j
  (List.range 8).foldl (fun out lane =>
    let input := ((List.range 8).map (fun j => block[index lane j]!)).toArray
    let result := forwardLane column input
    (List.range 8).foldl (fun out j => out.set! (index lane j) result[j]!) out) block

def fdctCols := transformLanes true

def fdctRows := transformLanes false

def fdct (block : Array (BitVec 32)) := fdctRows (fdctCols block)

set_option maxRecDepth 8192 in
theorem fdctCols_neutral : fdctCols (Array.replicate 64 128) = Array.replicate 64 0 := by decide +kernel

set_option maxRecDepth 8192 in
theorem fdctRows_zero : fdctRows (Array.replicate 64 0) = Array.replicate 64 0 := by decide +kernel

theorem fdct_neutral : fdct (Array.replicate 64 128) = Array.replicate 64 0 := by
  rw [fdct, fdctCols_neutral, fdctRows_zero]

end GoLean.Image.Jpeg
