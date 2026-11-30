import GoLean.Compress.Flate.FastHistory
import GoLean.Compress.Flate.HashWords
import GoLean.Compress.Flate.LittleEndian
import GoLean.Compress.Flate.TokenState

namespace GoLean.Compress.Flate

open FastHistory

structure LevelOne where
  history : History := { current := blockSize }
  table : List (Nat × Int) := []

private def read64 (src : List (BitVec 8)) (pos : Nat) : BitVec 64 :=
  BitVec.ofNat 64 ((loadLE64 32 true src (Int.ofNat pos)).getD 0)

private def key (wide : Bool) (value : BitVec 64) : Nat :=
  (hashLen value (if wide then 17 else 15) 5).toNat

private def lookup (table : List (Nat × Int)) (hash : Nat) : Int :=
  (table.find? fun x => x.1 == hash).map Prod.snd |>.getD 0

private def set (table : List (Nat × Int)) (hash : Nat) (position : Int) : List (Nat × Int) :=
  (hash, position) :: table.filter (fun x => x.1 != hash)

private def extendBack (src : List (BitVec 8)) (nextEmit : Nat) :
    Nat → Nat → Nat → Nat → Nat × Nat × Nat
  | 0, s, t, length => (s, t, length)
  | fuel + 1, s, t, length =>
    if t > 0 && s > nextEmit && src[t-1]? == src[s-1]? then
      extendBack src nextEmit fuel (s - 1) (t - 1) (length + 1)
    else (s, t, length)

private inductive Work where
  | search (s : Nat) (value : BitVec 64)
  | matched (s t next : Nat)
  | finish

private def indexInterior (src : List (BitVec 8)) (current : Int) (stop : Nat) :
    Nat → Nat → List (Nat × Int) → List (Nat × Int)
  | 0, _, table => table
  | fuel + 1, pos, table =>
    if pos ≥ stop then table
    else
      let value := read64 src pos
      let table := [0, 2, 4].foldl (fun table delta =>
        set table (key true (value >>> (BitVec.ofNat 64 (8 * delta))))
          (current + Int.ofNat (pos + delta))) table
      indexInterior src current stop fuel (pos + 7) table

private def encodeLoop (wide : Bool) (src : List (BitVec 8)) (current : Int) (limit : Nat) :
    Nat → Work → Nat → List (Nat × Int) → TokenState → List (Nat × Int) × TokenState
  | 0, _, _, table, dst => (table, dst)
  | fuel + 1, work, nextEmit, table, dst =>
    let save := fun table hash pos => set table hash (current + Int.ofNat pos)
    let matchAt := fun (s : Nat) (value : BitVec 64) (candidate : Int) (inclusive : Bool) =>
      let t := candidate - current
      let distance := Int.ofNat s - t
      if t ≥ 0 && (distance < 32768 || inclusive && distance == 32768) &&
        (loadLE32 32 true src t) == some (value.toNat % 2^32) then some t.toNat else none
    match work with
    | .finish =>
      (table, if dst.n == 0 then dst else emitLiterals dst ((src.drop nextEmit).map fun (b : BitVec 8) => UInt8.ofNat b.toNat))
    | .search s value =>
      let next := s + 2 + (s - nextEmit) / 32
      if next > limit then encodeLoop wide src current limit fuel .finish nextEmit table dst
      else
        let hash := key wide value
        let candidate := lookup table hash
        let now := read64 src next
        let table := save table hash s
        let hash := key wide now
        if let some t := matchAt s value candidate false then
          encodeLoop wide src current limit fuel (.matched s t next) nextEmit (save table hash next) dst
        else
          let candidate := lookup table hash
          let table := save table hash next
          if let some t := matchAt next now candidate false then
            encodeLoop wide src current limit fuel (.matched next t (next + 1)) nextEmit
              (if wide then table else save table hash (next + 1)) dst
          else encodeLoop wide src current limit fuel (.search (next + 1) (now >>> 8)) nextEmit table dst
    | .matched s t next =>
      let length := 4 + (matchLenLong (s + 4) (t + 4) src).getD 0
      let (s, t, length) := extendBack src nextEmit (s - nextEmit) s t length
      let lit := ((src.drop nextEmit).take (s - nextEmit)).map fun (b : BitVec 8) => UInt8.ofNat b.toNat
      let dst := tokensAddMatchLong (emitLiterals dst lit) (Int.ofNat length) (UInt32.ofNat (s - t - 1))
      let nextEmit := s + length
      let s := if next ≥ nextEmit then next + 1 else nextEmit
      if s ≥ limit then
        let table := if s + length + 8 < src.length then save table (key wide (read64 src s)) s else table
        encodeLoop wide src current limit fuel .finish nextEmit table dst
      else
        let table := if wide then
          indexInterior src current (s - 5) (length / 7 + 2) (s - length + 2) table
          else table
        let value := read64 src (s - 2)
        let table := save table (key wide value) (s - 2)
        let table := if wide then save table (key wide (value >>> 8)) (s - 1) else table
        let value := value >>> 16
        let hash := key wide value
        let candidate := lookup table hash
        let table := save table hash s
        let work := match matchAt s value candidate true with
          | some t => Work.matched s t next
          | none => Work.search (s + 1) (value >>> 8)
        encodeLoop wide src current limit fuel work nextEmit table dst

private def rebase (state : LevelOne) : LevelOne :=
  if state.history.current < resetThreshold then state
  else
    let current := state.history.current
    let limit := current + Int.ofNat state.history.bytes.size - 32768
    { history := { state.history with current := 32768 }
      table := if state.history.bytes.isEmpty then []
        else (state.table.filter (fun x => x.2 > limit)).map (fun (hash, pos) => (hash, pos - current + 32768)) }

private def encodeFast (wide : Bool) (state : LevelOne) (dst : TokenState) (input : Array (BitVec 8)) :
    Option (LevelOne × TokenState) := do
  let state := rebase state
  let (start, history) ← addBlock state.history input
  if input.size < 13 then return ({ state with history := history }, { dst with n := UInt16.ofNat input.size })
  let src := history.bytes.toList
  let (table, dst) := encodeLoop wide src history.current (src.length - 11) (3 * input.size + 3)
    (.search start (read64 src start)) start state.table dst
  return (⟨history, table⟩, dst)

/-- Go 1.27.0 compress/flate/level1.go:13–197. The table omits zero entries.
The caller provides a valid history and enough token backing storage. -/
def encodeLevelOne := encodeFast false

/-- Go 1.27.0 compress/flate/level2.go:18–191. Uses the wider hash table and
indexes positions within and immediately before a match boundary. -/
def encodeLevelTwo := encodeFast true

theorem encodeLevelOne_shortCount (dst : TokenState) :
    (encodeLevelOne {} dst #[32]).map (fun (_, out) => out.n) = some 1 := rfl

theorem encodeLevelOne_repeatedBytes (dst : TokenState)
    (h : dst.n = 0) :
    (encodeLevelOne {} dst (Array.replicate 16 97)).map (fun (_, out) => out.n) = some 3 := by
  rcases dst with ⟨n, filled, lit, extra, off, backing⟩
  cases h
  rfl

theorem encodeLevelTwo_shortCount (dst : TokenState) :
    (encodeLevelTwo {} dst #[32]).map (fun (_, out) => out.n) = some 1 := rfl

theorem encodeLevelTwo_repeatedBytes (dst : TokenState) (h : dst.n = 0) :
    (encodeLevelTwo {} dst (Array.replicate 16 97)).map (fun (_, out) => out.n) = some 3 := by
  rcases dst with ⟨n, filled, lit, extra, off, backing⟩
  cases h
  rfl

structure LevelThree where
  history : History := { current := blockSize }
  table : List (Nat × Int × Int) := []

private def lookupPair (table : List (Nat × Int × Int)) (hash : Nat) : Int × Int :=
  (table.find? fun x => x.1 == hash).map Prod.snd |>.getD (0, 0)

private def keyThree (value : BitVec 64) : Nat := (hashLen value 16 5).toNat

private def saveThree (table : List (Nat × Int × Int)) (current : Int)
    (pos : Nat) (value : BitVec 64) : List (Nat × Int × Int) :=
  let hash := keyThree value
  (hash, current + Int.ofNat pos, (lookupPair table hash).1) ::
    table.filter (fun x => x.1 != hash)

private def indexThree (src : List (BitVec 8)) (current : Int) (stop : Nat) :
    Nat → Nat → List (Nat × Int × Int) → List (Nat × Int × Int)
  | 0, _, table => table
  | fuel + 1, pos, table =>
    if pos ≥ stop then table
    else indexThree src current stop fuel (pos + 6) (saveThree table current pos (read64 src pos))

private def encodeThreeLoop (src : List (BitVec 8)) (current : Int) (limit : Nat) :
    Nat → Work → Nat → List (Nat × Int × Int) → TokenState →
      List (Nat × Int × Int) × TokenState
  | 0, _, _, table, dst => (table, dst)
  | fuel + 1, work, nextEmit, table, dst =>
    let save := fun table pos value => saveThree table current pos value
    let minOffset := fun (s : Nat) => current + Int.ofNat s - 32764
    let matchesWord := fun (value : BitVec 64) (candidate : Int) =>
      loadLE32 32 true src (candidate - current) == some (value.toNat % 2^32)
    let lengthAt := fun (s : Nat) (candidate : Int) =>
      (matchLenLong (s + 4) ((candidate - current).toNat + 4) src).getD 0
    match work with
    | .finish =>
      (table, if dst.n == 0 then dst else emitLiterals dst ((src.drop nextEmit).map fun (b : BitVec 8) => UInt8.ofNat b.toNat))
    | .search s value =>
      let next := s + 1 + (s - nextEmit) / 128
      if next > limit then encodeThreeLoop src current limit fuel .finish nextEmit table dst
      else
        let (recent, older) := lookupPair table (keyThree value)
        let table := save table s value
        let bound := minOffset s
        let candidate :=
          if recent < bound then none
          else if matchesWord value recent then
            some (if older ≥ bound && matchesWord value older && lengthAt s older > lengthAt s recent
              then older else recent)
          else if older > bound && matchesWord value older then some older else none
        let work := match candidate with
          | some t => Work.matched s (t - current).toNat next
          | none => Work.search next (read64 src next)
        encodeThreeLoop src current limit fuel work nextEmit table dst
    | .matched s t next =>
      let length := 4 + (matchLenLong (s + 4) (t + 4) src).getD 0
      let (s, t, length) := extendBack src nextEmit (s - nextEmit) s t length
      let lit := ((src.drop nextEmit).take (s - nextEmit)).map fun (b : BitVec 8) => UInt8.ofNat b.toNat
      let dst := tokensAddMatchLong (emitLiterals dst lit) (Int.ofNat length) (UInt32.ofNat (s - t - 1))
      let nextEmit := s + length
      let s := if next ≥ nextEmit then next + 1 else nextEmit
      if s ≥ limit then
        let t := t + length
        let table := if t + 8 < src.length && t > 0 then save table t (read64 src t) else table
        encodeThreeLoop src current limit fuel .finish nextEmit table dst
      else
        let table := indexThree src current (s - 5) (length / 6 + 2) (s - length + 2) table
        let value := read64 src (s - 2)
        let table := save table (s - 2) value
        let table := save table (s - 1) (value >>> 8)
        let value := value >>> 16
        let (recent, older) := lookupPair table (keyThree value)
        let table := save table s value
        let bound := minOffset s
        let work :=
          if recent > bound && matchesWord value recent then .matched s (recent - current).toNat next
          else if recent > bound && older > bound && matchesWord value older then
            .matched s (older - current).toNat next
          else .search (s + 1) (value >>> 8)
        encodeThreeLoop src current limit fuel work nextEmit table dst

private def rebaseThree (state : LevelThree) : LevelThree :=
  if state.history.current < resetThreshold then state
  else
    let current := state.history.current
    let limit := current + Int.ofNat state.history.bytes.size - 32768
    let shift := fun pos => if pos ≤ limit then 0 else pos - current + 32768
    { history := { state.history with current := 32768 }
      table := if state.history.bytes.isEmpty then []
        else (state.table.map fun (hash, recent, older) => (hash, shift recent, shift older)).filter
          (fun (_, recent, older) => recent != 0 || older != 0) }

/-- Go 1.27.0 compress/flate/level3.go:20–228. Each sparse entry holds
the two most recent offsets written to the slot, in insertion order. -/
def encodeLevelThree (state : LevelThree) (dst : TokenState) (input : Array (BitVec 8)) :
    Option (LevelThree × TokenState) := do
  let state := rebaseThree state
  let (start, history) ← addBlock state.history input
  if input.size < 13 then return ({ state with history := history }, { dst with n := UInt16.ofNat input.size })
  let src := history.bytes.toList
  let (table, dst) := encodeThreeLoop src history.current (src.length - 11) (3 * input.size + 3)
    (.search start (read64 src start)) start state.table dst
  return (⟨history, table⟩, dst)

theorem encodeLevelThree_shortCount (dst : TokenState) :
    (encodeLevelThree {} dst #[32]).map (fun (_, out) => out.n) = some 1 := rfl

theorem encodeLevelThree_repeatedBytes (dst : TokenState) (h : dst.n = 0) :
    (encodeLevelThree {} dst (Array.replicate 16 97)).map (fun (_, out) => out.n) = some 2 := by
  rcases dst with ⟨n, filled, lit, extra, off, backing⟩
  cases h
  rfl

structure LevelFour where
  history : History := { current := blockSize }
  short : List (Nat × Int) := []
  long : List (Nat × Int) := []

private def shortKey (value : BitVec 64) : Nat := (hashLen value 15 4).toNat
private def longKey (value : BitVec 64) : Nat := (hashLen value 15 7).toNat

private def indexFour (src : List (BitVec 8)) (current : Int) (stop : Nat) :
    Nat → Nat → LevelFour → LevelFour
  | 0, _, state => state
  | fuel + 1, pos, state =>
    if pos ≥ stop then state
    else
      let value := read64 src pos
      let next := value >>> 8
      let absolute := current + Int.ofNat pos
      let long := set (set state.long (longKey value) absolute) (longKey next) (absolute + 1)
      let short := set state.short (shortKey next) (absolute + 1)
      indexFour src current stop fuel (pos + 3) { state with short := short, long := long }

private def encodeFourLoop (src : List (BitVec 8)) (current : Int) (limit : Nat) :
    Nat → Nat → BitVec 64 → Nat → LevelFour → TokenState → LevelFour × TokenState
  | 0, _, _, _, state, dst => (state, dst)
  | fuel + 1, s, value, nextEmit, state, dst =>
    let save := fun (state : LevelFour) (pos : Nat) (value : BitVec 64) =>
      let offset := current + Int.ofNat pos
      { state with
        short := set state.short (shortKey value) offset
        long := set state.long (longKey value) offset }
    let candidate := fun (pos : Nat) (v : BitVec 64) (entry : Int) =>
      let t := entry - current
      if t ≥ 0 && Int.ofNat pos - t < 32768 &&
        loadLE32 32 true src t == some (v.toNat % 2^32) then some t.toNat else none
    let finish := fun (state : LevelFour) (dst : TokenState) (nextEmit : Nat) =>
      (state, if dst.n == 0 then dst else emitLiterals dst ((src.drop nextEmit).map fun (b : BitVec 8) => UInt8.ofNat b.toNat))
    let next := s + 1 + (s - nextEmit) / 64
    if next > limit then finish state dst nextEmit
    else
      let short := lookup state.short (shortKey value)
      let long := lookup state.long (longKey value)
      let now := read64 src next
      let state := save state s value
      let selected :=
        if let some t := candidate s value long then some (s, t)
        else if let some t := candidate s value short then
          if let some later := candidate next now (lookup state.long (longKey now)) then
            let a := (matchLenLong (s + 4) (t + 4) src).getD 0
            let b := (matchLenLong (next + 4) (next - later + 4) src).getD 0
            some (if b > a then (next, later) else (s, t))
          else some (s, t)
        else none
      match selected with
      | none => encodeFourLoop src current limit fuel next now nextEmit state dst
      | some (s, t) =>
        let length := 4 + (matchLenLong (s + 4) (t + 4) src).getD 0
        let (s, t, length) := extendBack src nextEmit (s - nextEmit) s t length
        let lit := ((src.drop nextEmit).take (s - nextEmit)).map fun (b : BitVec 8) => UInt8.ofNat b.toNat
        let dst := tokensAddMatchLong (emitLiterals dst lit) (Int.ofNat length) (UInt32.ofNat (s - t - 1))
        let nextEmit := s + length
        let s := if next ≥ nextEmit then next + 1 else nextEmit
        if s ≥ limit then
          let state := if s + 8 < src.length then save state s (read64 src s) else state
          finish state dst nextEmit
        else
          let state := indexFour src current (s - 1) (s - next + 1) next state
          let value := read64 src (s - 1)
          encodeFourLoop src current limit fuel s (value >>> 8) nextEmit (save state (s - 1) value) dst

private def rebaseFour (state : LevelFour) : LevelFour :=
  if state.history.current < resetThreshold then state
  else
    let current := state.history.current
    let limit := current + Int.ofNat state.history.bytes.size - 32768
    let shift := fun table => if state.history.bytes.isEmpty then []
      else (table.filter (fun (x : Nat × Int) => x.2 > limit)).map (fun (key, pos) => (key, pos - current + 32768))
    { history := { state.history with current := 32768 }
      short := shift state.short
      long := shift state.long }

/-- Go 1.27.0 compress/flate/level4.go:14–212. Uses distinct short and
long hashes, including one-position lookahead before selecting a short match. -/
def encodeLevelFour (state : LevelFour) (dst : TokenState) (input : Array (BitVec 8)) :
    Option (LevelFour × TokenState) := do
  let state := rebaseFour state
  let (start, history) ← addBlock state.history input
  let state := { state with history := history }
  if input.size < 13 then return (state, { dst with n := UInt16.ofNat input.size })
  let src := history.bytes.toList
  return encodeFourLoop src history.current (src.length - 11) (2 * input.size + 2)
    start (read64 src start) start state dst

theorem encodeLevelFour_shortCount (dst : TokenState) :
    (encodeLevelFour {} dst #[32]).map (fun (_, out) => out.n) = some 1 := rfl

theorem encodeLevelFour_repeatedBytes (dst : TokenState) (h : dst.n = 0) :
    (encodeLevelFour {} dst (Array.replicate 16 97)).map (fun (_, out) => out.n) = some 2 := by
  rcases dst with ⟨n, filled, lit, extra, off, backing⟩
  cases h
  rfl

structure LevelFive where
  history : History := { current := blockSize }
  short : List (Nat × Int) := []
  long : List (Nat × Int × Int) := []

private def saveFiveLong (state : LevelFive) (current : Int) (pos : Nat) (value : BitVec 64) :
    LevelFive :=
  let hash := longKey value
  { state with long := (hash, current + Int.ofNat pos, (lookupPair state.long hash).1) ::
      state.long.filter (fun x => x.1 != hash) }

private def saveFiveShort (state : LevelFive) (current : Int) (pos : Nat) (value : BitVec 64) :
    LevelFive :=
  { state with short := set state.short (shortKey value) (current + Int.ofNat pos) }

private def saveFive (state : LevelFive) (current : Int) (pos : Nat) (value : BitVec 64) :
    LevelFive :=
  saveFiveLong (saveFiveShort state current pos value) current pos value

private def indexFive (src : List (BitVec 8)) (current : Int) (stop : Nat) :
    Nat → Nat → LevelFive → LevelFive
  | 0, _, state => state
  | fuel + 1, pos, state =>
    if pos ≥ stop then state
    else
      let value := read64 src pos
      let state := saveFiveLong state current pos value
      let state := saveFiveShort state current (pos + 1) (value >>> 8)
      indexFive src current stop fuel (pos + 3) state

private def indexSix (src : List (BitVec 8)) (current : Int) (stop : Nat)
    (includeNext : Bool) : Nat → Nat → LevelFive → LevelFive
  | 0, _, state => state
  | fuel + 1, pos, state =>
    if pos ≥ stop then state
    else
      let value := read64 src pos
      let state := saveFive state current pos value
      let state := if includeNext then saveFiveLong state current (pos + 1) (value >>> 8)
        else state
      indexSix src current stop includeNext fuel (pos + 2) state

private def encodeFiveLoop (six : Bool) (src : List (BitVec 8)) (current : Int) (limit : Nat) :
    Nat → Nat → BitVec 64 → Nat → Nat → LevelFive → TokenState → LevelFive × TokenState
  | 0, _, _, _, _, state, dst => (state, dst)
  | fuel + 1, s, value, nextEmit, repeatOffset, state, dst =>
    let candidate := fun (pos : Nat) (v : BitVec 64) (entry : Int) =>
      let t := entry - current
      if t ≥ 0 && Int.ofNat pos - t < 32768 &&
        loadLE32 32 true src t == some (v.toNat % 2^32) then some t.toNat else none
    let validDistance := fun (pos : Nat) (entry : Int) =>
      Int.ofNat pos - (entry - current) < 32768
    let limited := fun (pos target : Nat) =>
      4 + (matchLenLimited (pos + 4) (target + 4) src).getD 0
    let finish := fun (state : LevelFive) (dst : TokenState) (nextEmit : Nat) =>
      (state, if dst.n == 0 then dst else emitLiterals dst ((src.drop nextEmit).map fun (b : BitVec 8) => UInt8.ofNat b.toNat))
    let next := s + 1 + (s - nextEmit) / (if six then 128 else 64)
    if next > limit then finish state dst nextEmit
    else
      let short := lookup state.short (shortKey value)
      let (recent, older) := lookupPair state.long (longKey value)
      let now := read64 src next
      let state := saveFive state current s value
      let nextPair := lookupPair state.long (longKey now)
      let selected :=
        if let some t := candidate s value recent then
          if let some t2 := candidate s value older then
            let newer := limited s t
            let olderLength := limited s t2
            some (if olderLength > newer then (s, t2, olderLength) else (s, t, newer))
          else some (s, t, 0)
        else if let some t := if validDistance s recent then candidate s value older else none then
          some (s, t, 0)
        else if let some t := candidate s value short then
          let length := limited s t
          let repeated : Option (Nat × Nat) := if six && repeatOffset ≤ s + 1 then
              let target := s + 1 - repeatOffset
              if loadLE32 32 true src (Int.ofNat target) == some ((value >>> 8).toNat % 2^32)
                then some (target, limited (s + 1) target) else none
            else none
          if let some (target, count) := repeated.filter (fun r => r.2 > length) then
            some (s + 1, target, count)
          else if validDistance next nextPair.1 then
            let best := (s, t, length)
            let choose := fun (best : Nat × Nat × Nat) entry =>
              if let some target := candidate next now entry then
                let count := limited next target
                if count > best.2.2 then (next, target, count) else best
              else best
            let recent := choose best nextPair.1
            some (if six || recent.2.2 == length then choose recent nextPair.2 else recent)
          else some (s, t, length)
        else none
      match selected with
      | none => encodeFiveLoop six src current limit fuel next now nextEmit repeatOffset state dst
      | some (s, t, length) =>
        let state := saveFive state current next now
        let length := if length == 0 then 4 + (matchLenLong (s + 4) (t + 4) src).getD 0
          else if length == 258 then length + (matchLenLong (s + length) (t + length) src).getD 0
          else length
        let (s, t, length) :=
          if (six || length < 30) && s + length < limit then
            let (recent, older) := lookupPair state.long (longKey (read64 src (s + length)))
            let pos := s + 2
            let targetOf := fun entry (count : Nat) => entry - current - Int.ofNat count + 2
            let choose := fun (best : Nat × Nat × Nat) entry =>
              let target := targetOf entry best.2.2
              let distance := Int.ofNat pos - target
              if target ≥ 0 && distance > 0 && distance < 32768 then
                let longer := (matchLenLong pos target.toNat src).getD 0
                if longer > best.2.2 then (pos, target.toNat, longer) else best
              else best
            let best := choose (s, t, length) recent
            if six && Int.ofNat pos - targetOf recent length < 32768 then choose best older else best
          else (s, t, length)
        let (s, t, length) := extendBack src nextEmit (s - nextEmit) s t length
        let lit := ((src.drop nextEmit).take (s - nextEmit)).map fun (b : BitVec 8) => UInt8.ofNat b.toNat
        let dst := tokensAddMatchLong (emitLiterals dst lit) (Int.ofNat length) (UInt32.ofNat (s - t - 1))
        let nextEmit := s + length
        let s := if next ≥ nextEmit then next + 1 else nextEmit
        if s ≥ limit then
          let state := if six then indexSix src current (src.length - 8) false src.length (next + 1) state
            else state
          finish state dst nextEmit
        else if six then
          let state := indexSix src current (s - 1) true (s - next + 1) (next + 1) state
          encodeFiveLoop six src current limit fuel s (read64 src s) nextEmit (nextEmit - length - t) state dst
        else
          let pos := s - length + 1
          let state := if pos < s - 1 then
              let value := read64 src pos
              let state := saveFive state current pos value
              let state := saveFiveLong state current (pos + 1) (value >>> 8)
              let state := saveFiveShort state current (pos + 2) (value >>> 16)
              indexFive src current (s - 1) (length / 3 + 2) (pos + 4) state
            else state
          let value := read64 src (s - 1)
          encodeFiveLoop six src current limit fuel s (value >>> 8) nextEmit repeatOffset
            (saveFive state current (s - 1) value) dst

private def rebaseFive (state : LevelFive) : LevelFive :=
  if state.history.current < resetThreshold then state
  else
    let current := state.history.current
    let limit := current + Int.ofNat state.history.bytes.size - 32768
    let shift := fun pos => if pos ≤ limit then 0 else pos - current + 32768
    { history := { state.history with current := 32768 }
      short := if state.history.bytes.isEmpty then []
        else (state.short.filter (fun x => x.2 > limit)).map (fun (hash, pos) => (hash, shift pos))
      long := if state.history.bytes.isEmpty then []
        else (state.long.filter (fun x => x.2.1 > limit)).map
          (fun (hash, recent, older) => (hash, shift recent, shift older)) }

private def encodePaired (six : Bool) (state : LevelFive) (dst : TokenState) (input : Array (BitVec 8)) :
    Option (LevelFive × TokenState) := do
  let state := rebaseFive state
  let (start, history) ← addBlock state.history input
  let state := { state with history := history }
  if input.size < 13 then return (state, { dst with n := UInt16.ofNat input.size })
  let src := history.bytes.toList
  return encodeFiveLoop six src history.current (src.length - 11) (2 * input.size + 2)
    start (read64 src start) start 1 state dst

/-- Go 1.27.0 compress/flate/level5.go:15–289. -/
def encodeLevelFive := encodePaired false

/-- Go 1.27.0 compress/flate/level6.go:15–301. Adds repeat-distance matching,
checks both candidates at match ends, and indexes more positions. -/
def encodeLevelSix := encodePaired true

theorem encodeLevelFive_shortCount (dst : TokenState) :
    (encodeLevelFive {} dst #[32]).map (fun (_, out) => out.n) = some 1 := rfl

theorem encodeLevelFive_repeatedBytes (dst : TokenState) (h : dst.n = 0) :
    (encodeLevelFive {} dst (Array.replicate 16 97)).map (fun (_, out) => out.n) = some 2 := by
  rcases dst with ⟨n, filled, lit, extra, off, backing⟩
  cases h
  rfl

theorem encodeLevelSix_shortCount (dst : TokenState) :
    (encodeLevelSix {} dst #[32]).map (fun (_, out) => out.n) = some 1 := rfl

theorem encodeLevelSix_repeatedBytes (dst : TokenState) (h : dst.n = 0) :
    (encodeLevelSix {} dst (Array.replicate 16 97)).map (fun (_, out) => out.n) = some 2 := by
  rcases dst with ⟨n, filled, lit, extra, off, backing⟩
  cases h
  rfl

end GoLean.Compress.Flate
