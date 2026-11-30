namespace GoLean.Math.Big.NatBitObservers

private def wordLength (word : Nat) : Nat := if word == 0 then 0 else word.log2 + 1

/-- Go 1.27.0 math/big/arith.go:58–60. -/
def nlz (width word : Nat) : Nat := width - wordLength word

/-- Go 1.27.0 math/big/nat.go:383–401. Saturating the bits below the
    highest set bit leaves its position unchanged. -/
def bitLen (width : Nat) (words : List Nat) : Nat :=
  match words.reverse with
  | [] => 0
  | top :: rest => width * rest.length + wordLength top

private def trailingWord (width word : Nat) : Nat :=
  let rec count : Nat → Nat → Nat
    | 0, _ => 0
    | fuel + 1, x => if x % 2 == 1 then 0 else 1 + count fuel (x / 2)
  count width word

/-- Go 1.27.0 math/big/nat.go:403–415, on normalized magnitude words. -/
def trailingZeroBits (width : Nat) : List Nat → Nat
  | [] => 0
  | word :: rest =>
    if word == 0 then width + trailingZeroBits width rest else trailingWord width word

/-- Go 1.27.0 math/big/nat.go:417–427. Called only for nonzero magnitudes. -/
def isPow2 (width : Nat) (words : List Nat) : Nat × Bool :=
  let nonzero := words.dropWhile (· == 0)
  match nonzero with
  | [top] =>
    let k := trailingWord width top
    if top == 2^k then ((words.length-1)*width+k, true) else (0, false)
  | _ => (0, false)

/-- Go 1.27.0 math/big/nat.go:521–528. -/
def bit (width : Nat) (words : List Nat) (i : Nat) : Nat :=
  (words[i / width]?.getD 0 / 2^(i % width)) % 2

/-- Go 1.27.0 math/big/nat.go:530–550, on normalized magnitude words. -/
def sticky (width : Nat) (words : List Nat) (i : Nat) : Bool :=
  let j := i / width
  if j >= words.length then !words.isEmpty
  else (words.take j).any (· != 0) || words[j]?.getD 0 % 2^(i % width) != 0

theorem nlz_zero (w : Nat) : nlz w 0 = w := by simp [nlz, wordLength]
theorem bitLen_empty (w : Nat) : bitLen w [] = 0 := rfl
theorem trailingZeroBits_boundary : trailingZeroBits 64 [0, 8] = 67 := rfl
theorem isPow2_boundary : isPow2 64 [0, 8] = (67,true) := rfl
theorem bit_boundary : bit 64 [0, 8] 67 = 1 := rfl
theorem sticky_exclusive : sticky 64 [0, 8] 67 = false ∧ sticky 64 [0, 8] 68 = true := ⟨rfl,rfl⟩

end GoLean.Math.Big.NatBitObservers
