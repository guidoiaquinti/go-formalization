import GoLean.Compress.Flate.MatchCodes
import GoLean.Compress.Flate.TokenFields

namespace GoLean.Compress.Flate

/-- The counter and array widths are those in Go 1.27.0 token.go:131–138.
    Index functions model fixed arrays on their valid index ranges. -/
structure TokenState where
  n : UInt16
  nFilled : Int
  literalHist : Nat → UInt16
  extraHist : Nat → UInt16
  offsetHist : Nat → UInt16
  backing : Nat → UInt32

private def put {α : Type} (array : Nat → α) (i : Nat) (value : α) : Nat → α :=
  fun j => if j == i then value else array j

/-- Go 1.27.0 token.go:141–150. -/
def tokensReset (t : TokenState) : TokenState :=
  if t.n == 0 then t
  else { t with
    n := 0
    nFilled := 0
    literalHist := fun _ => 0
    extraHist := fun _ => 0
    offsetHist := fun _ => 0 }

/-- Go 1.27.0 token.go:181–185. -/
def tokensAddLiteral (t : TokenState) (lit : UInt8) : TokenState :=
  { t with
    backing := put t.backing t.n.toNat (UInt32.ofNat lit.toNat)
    literalHist := put t.literalHist lit.toNat (t.literalHist lit.toNat + 1)
    n := t.n + 1 }

/-- Go 1.27.0 token.go:172–178. -/
def emitLiterals (dst : TokenState) (lit : List UInt8) : TokenState :=
  lit.foldl tokensAddLiteral dst

/-- Go 1.27.0 token.go:277–281, with endBlockMarker from huffman_bit_writer.go. -/
def tokensAddEOB (t : TokenState) : TokenState :=
  { t with
    backing := put t.backing t.n.toNat 256
    extraHist := put t.extraHist 0 (t.extraHist 0 + 1)
    n := t.n + 1 }

/-- A view rooted at the receiver's backing array. Reads and writes take the
    current receiver so an old view observes later writes to that storage. -/
structure TokenView where
  length : Nat
  capacity : Nat

/-- Go 1.27.0 token.go:284–286. -/
def tokensSlice (t : TokenState) : TokenView := ⟨t.n.toNat, 65536⟩

/-- Read after reslicing to capacity. -/
def tokenViewRead (view : TokenView) (t : TokenState) (i : Nat) : Option UInt32 :=
  if i < view.capacity then some (t.backing i) else none

/-- Write after reslicing to capacity. -/
def tokenViewWrite (view : TokenView) (t : TokenState) (i : Nat) (value : UInt32) :
    TokenState :=
  if i < view.capacity then { t with backing := put t.backing i value } else t

private def addMatch (t : TokenState) (length offset : UInt32) (code : Nat) : TokenState :=
  let lengthCode := lengthCode (BitVec.ofNat 8 length.toNat) + 1
  let written := (1 : UInt32) <<< 30 ||| (length <<< 22) ||| offset ||| (UInt32.ofNat code <<< 16)
  { t with
    backing := put t.backing t.n.toNat written
    extraHist := put t.extraHist lengthCode (t.extraHist lengthCode + 1)
    offsetHist := put t.offsetHist (code % 32) (t.offsetHist (code % 32) + 1)
    n := t.n + 1 }

/-- Go 1.27.0 compress/flate/token.go:242–250. -/
def tokensAddMatch (t : TokenState) (length offset : UInt32) : TokenState :=
  addMatch t length offset (offsetCode offset.toNat)

private def longMatch (offset : UInt32) (code : Nat) : Nat → Int → TokenState → TokenState
  | 0, _, t => t
  | fuel + 1, remaining, t =>
    if remaining ≤ 0 then t
    else
      let chunk := if remaining ≤ 258 then remaining else if remaining > 261 then 258 else 255
      longMatch offset code fuel (remaining - chunk) (addMatch t (UInt32.ofNat ((chunk - 3) % 2^32).toNat) offset code)

/-- Go 1.27.0 compress/flate/token.go:254–274. -/
def tokensAddMatchLong (t : TokenState) (length : Int) (offset : UInt32) : TokenState :=
  longMatch offset (offsetCode offset.toNat) (length.toNat / 255 + 1) length t

/-- Go 1.27.0 compress/flate/token.go:160–169. -/
def tokensIndexTokens (t : TokenState) (input : List (BitVec 32)) : TokenState :=
  input.foldl (fun dst word =>
    if word.toNat < 2^30 then tokensAddLiteral dst (UInt8.ofNat (tokenLiteral word))
    else tokensAddMatch dst (UInt32.ofNat (tokenLength word)) (UInt32.ofNat (tokenOffset word % 65536)))
    (tokensReset t)

/-- Go 1.27.0 compress/flate/token.go:153–157. -/
def indexTokens (input : List (BitVec 32)) : TokenState :=
  tokensIndexTokens ⟨0, 0, fun _ => 0, fun _ => 0, fun _ => 0, fun _ => 0⟩ input

structure IndexedTables where
  literals : List UInt16
  offsets : List UInt16
  literalCount : Nat
  offsetCount : Nat
  panic : Bool := false

private def lastNonzero (table : List UInt16) : Nat :=
  table.length - (table.reverse.takeWhile (· == 0)).length

/-- Go 1.27.0 compress/flate/huffman_bit_writer.go:777–802. -/
def writerIndexTokens (t : TokenState) (last : UInt16) : IndexedTables :=
  let literals := (List.range 256).map t.literalHist ++ (List.range 32).map t.extraHist ++ [last]
  let offsets := (List.range 32).map t.offsetHist
  if t.n == 0 then ⟨literals, offsets, 0, 0, false⟩
  else
    let n := lastNonzero literals
    let m := lastNonzero offsets
    if n == 0 then ⟨literals, offsets, 0, 0, true⟩
    else if m == 0 then ⟨literals, 1 :: offsets.drop 1, n, 1, false⟩
    else ⟨literals, offsets, n, m, false⟩

theorem tokensAddMatch_count (t : TokenState) (length offset : UInt32) :
    (tokensAddMatch t length offset).n = t.n + 1 := rfl

theorem tokensAddMatchLong_zero (t : TokenState) (offset : UInt32) :
    tokensAddMatchLong t 0 offset = t := rfl

theorem tokensIndexTokens_empty (t : TokenState) : tokensIndexTokens t [] = tokensReset t := rfl

theorem indexTokens_empty : (indexTokens []).n = 0 := rfl

theorem writerIndexTokens_zero (t : TokenState) (last : UInt16) (h : t.n = 0) :
    (writerIndexTokens t last).literalCount = 0 ∧ (writerIndexTokens t last).offsetCount = 0 := by
  simp [writerIndexTokens, h]

theorem tokensReset_zero_count (t : TokenState) (zero : t.n = 0) :
    tokensReset t = t := by simp [tokensReset, zero]

theorem tokensAddLiteral_written (t : TokenState) (lit : UInt8) :
    (tokensAddLiteral t lit).backing t.n.toNat = UInt32.ofNat lit.toNat := by
  simp [tokensAddLiteral, put]

theorem emitLiterals_empty (t : TokenState) : emitLiterals t [] = t := rfl

theorem tokensAddEOB_written (t : TokenState) :
    (tokensAddEOB t).backing t.n.toNat = 256 := by simp [tokensAddEOB, put]

theorem tokensSlice_last_cell (t : TokenState) :
    tokenViewRead (tokensSlice t) t 65535 = some (t.backing 65535) := by
  change (if 65535 < 65536 then some (t.backing 65535) else none) = _
  have bound : (65535 : Nat) < 65536 := by omega
  simp [bound]

end GoLean.Compress.Flate
