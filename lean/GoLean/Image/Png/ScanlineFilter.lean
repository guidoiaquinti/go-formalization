namespace GoLean.Image.Png

/-- Go 1.27.0, src/image/png/paeth.go:10–21, including native MinInt wrap. -/
def abs (width : Nat) (x : Int) : Int :=
  let word := BitVec.ofInt width x
  let mask : BitVec width := if word.toInt < 0 then -1 else 0
  ((word ^^^ mask) - mask).toInt

/-- Go 1.27.0, src/image/png/writer.go:89–94. -/
def abs8 (byte : Nat) : Nat := if byte < 128 then byte else 256 - byte

/-- Go 1.27.0, src/image/png/paeth.go:23–42. -/
def paeth (a b c : Nat) : Nat :=
  let da := Int.ofNat b - Int.ofNat c
  let db := Int.ofNat a - Int.ofNat c
  let dc := abs 64 (da + db)
  let da := abs 64 da
  let db := abs 64 db
  if da ≤ db && da ≤ dc then a else if db ≤ dc then b else c

/-- Go 1.27.0, src/image/png/paeth.go:47–71.
Permutation of the channel-wise walk into row order preserves dependencies. -/
def filterPaeth (current previous : Array Nat) (bpp : Nat) : Array Nat :=
  if bpp == 0 then current
  else (List.range current.size).foldl (fun row i =>
    let left := if i < bpp then 0 else row[i-bpp]!
    let corner := if i < bpp then 0 else previous[i-bpp]!
    row.set! i ((row[i]! + paeth left previous[i]! corner) % 256)) current

private def residual (current previous : Array Nat) (bpp method i : Nat) : Nat :=
  let left := if i < bpp then 0 else current[i-bpp]!
  let up := previous[i]!
  let corner := if i < bpp then 0 else previous[i-bpp]!
  let prediction := match method with
    | 1 => left
    | 2 => up
    | 3 => (left + up) / 2
    | 4 => paeth left up corner
    | _ => 0
  (current[i]! + 256 - prediction) % 256

private def candidate (current previous : Array Nat) (bpp method best : Nat) :
    Nat × Array Nat :=
  let (sum, dst, _) := (List.range current.size).foldl (fun (sum, dst, stopped) i =>
    if stopped then (sum, dst, true)
    else
      let value := residual current previous bpp method i
      let sum := sum + abs8 value
      (sum, dst.set! i value, i ≥ bpp && sum ≥ best))
    (0, Array.replicate current.size 165, false)
  (sum, dst)

/-- Go 1.27.0, src/image/png/writer.go:207–301.
The scratch rows start with bytes 165. Unvisited suffixes retain those bytes. -/
def filter (current previous : Array Nat) (bpp : Nat) : Nat × Array (Array Nat) :=
  let up := (List.range current.size).map (residual current previous bpp 2) |>.toArray
  let upCost := up.foldl (fun sum byte => sum + abs8 byte) 0
  let rows := #[current, Array.replicate current.size 165, up, Array.replicate current.size 165, Array.replicate current.size 165]
  let (winner, _, rows) := ([4, 0, 1, 3] : List Nat).foldl (fun (winner, best, rows) method =>
    let (cost, dst) := candidate current previous bpp method best
    let rows := if method == 0 then rows else rows.set! method dst
    if cost < best then (method, cost, rows) else (winner, best, rows)) (2, upCost, rows)
  (winner, rows)

theorem abs_zero (width : Nat) : abs width 0 = 0 := by simp [abs]
theorem abs8_midpoint : abs8 128 = 128 := rfl
theorem paeth_tie : paeth 1 4 3 = 1 := by decide
theorem filterPaeth_zeroBPP (current previous : Array Nat) :
    filterPaeth current previous 0 = current := rfl
theorem filter_empty : (filter #[] #[] 0).1 = 2 := by decide

end GoLean.Image.Png
