namespace GoLean.Encoding.Json.Intern

private def rotate17 (x : UInt32) : UInt32 := (x <<< 17) ||| (x >>> 15)

def hash64 (lo hi : UInt32) : UInt32 :=
  let mix := fun h word => rotate17 (h + word * 0xc2b2ae3d) * 0x27d4eb2f
  mix (mix 0x165667b9 lo) hi

private def little (bytes : List Nat) : Nat :=
  bytes.foldr (fun byte word => byte + 256 * word) 0

private def edgeHash (b : List Nat) : UInt32 :=
  let n := b.length
  if n >= 8 then
    let a := little (b.take 8)
    let z := little (b.drop (n - 8))
    hash64 a.toUInt32 (a / 2^32).toUInt32 ^^^ hash64 z.toUInt32 (z / 2^32).toUInt32
  else
    let width := if n >= 4 then 4 else 2
    hash64 (little (b.take width)).toUInt32 (little (b.drop (n - width))).toUInt32

structure Result where
  value : List Nat
  slot : Option Nat
  hit : Bool

def makeString (cache : Option (Nat → List Nat)) (b : List Nat) : Result :=
  if b.length < 2 || b.length > 256 then ⟨b,none,false⟩
  else match cache with
  | none => ⟨b,none,false⟩
  | some table =>
    let index := (edgeHash b).toNat % 256
    ⟨b,some index,table index == b⟩

theorem hash64_zero : hash64 0 0 = 4288251952 := by decide
theorem makeString_empty (cache : Option (Nat → List Nat)) :
    (makeString cache []).slot = none := rfl

end GoLean.Encoding.Json.Intern
