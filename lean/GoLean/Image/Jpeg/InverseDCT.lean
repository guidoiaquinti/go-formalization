import GoLean.Image.Jpeg.DCTMath

namespace GoLean.Image.Jpeg

private def rounded (x : Nat) (bits : Int) : BitVec 32 :=
  (c (BitVec.ofNat 64 x) bits).getD 0

/-- Go 1.27.0 image/jpeg/dct.go:362–527. The two passes share the
inverse permutation and rotations but use distinct shift schedules. -/
private def inverseLane (column : Bool) (x : Array (BitVec 32)) : Array (BitVec 32) :=
  let x0 := if column then x[0]! + 524288 else x[0]! <<< 17
  let x1 := if column then x[4]! else x[4]! <<< 17
  let evenShift := if column then 2 else 0
  let (x0,x1) := ((x0+x1).sshiftRight evenShift, (x0-x1).sshiftRight evenShift)
  let rotationShift := if column then 13 else 0
  let rotationBits := if column then 12 else 18
  let (x2,x3) := dctBox (x[2]!.sshiftRight rotationShift) (x[6]!.sshiftRight rotationShift)
    (rounded 311978311033955632 rotationBits) (-rounded 753182269664427492 rotationBits)
  let (x1,x2) := (x1+x2,x1-x2)
  let (x0,x3) := (x0+x3,x0-x3)

  let lift := if column then 0 else 7
  let x7 := x[1]! <<< lift
  let x4 := x[7]! <<< lift
  let (x7,x4) := (x7+x4,x7-x4)
  let invScale := rounded 815238614083298888 (if column then 14 else 8)
  let x5 := x[3]!.sshiftRight rotationShift * invScale
  let x6 := x[5]!.sshiftRight rotationShift * invScale
  let (x7,x5) := (x7+x5,x7-x5)
  let (x4,x6) := (x4+x6,x4-x6)

  let boxShift := if column then 14 else 2
  let (x4,x7) := dctBox (x4.sshiftRight boxShift) (x7.sshiftRight boxShift)
    (rounded 958619196450722178 12) (-rounded 640528868967736374 12)
  let (x5,x6) := dctBox (x5.sshiftRight boxShift) (x6.sshiftRight boxShift)
    (rounded 1130768441178740757 12) (-rounded 224923827593068887 12)
  let result := #[x0+x7,x1+x6,x2+x5,x3+x4,x3-x4,x2-x5,x1-x6,x0-x7]
  if column then result.map (fun v => v.sshiftRight 18) else result

private def transformLanes (column : Bool) (block : Array (BitVec 32)) :=
  let index := fun lane j => if column then 8*j+lane else 8*lane+j
  (List.range 8).foldl (fun out lane =>
    let input := ((List.range 8).map (fun j => block[index lane j]!)).toArray
    let result := inverseLane column input
    (List.range 8).foldl (fun out j => out.set! (index lane j) result[j]!) out) block

def idctRows := transformLanes false

def idctCols := transformLanes true

def idct (block : Array (BitVec 32)) := idctCols (idctRows block)

set_option maxRecDepth 8192 in
theorem idctRows_zero : idctRows (Array.replicate 64 0) = Array.replicate 64 0 := by decide +kernel

set_option maxRecDepth 8192 in
theorem idctCols_zero : idctCols (Array.replicate 64 0) = Array.replicate 64 0 := by decide +kernel

theorem idct_zero : idct (Array.replicate 64 0) = Array.replicate 64 0 := by
  rw [idct, idctRows_zero, idctCols_zero]

end GoLean.Image.Jpeg
