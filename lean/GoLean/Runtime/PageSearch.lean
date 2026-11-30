import GoLean.Runtime.PackedPageSummary

namespace GoLean.Runtime.PageSearch

private def absent : UInt64 := 0xffffffffffffffff

private def pageFree (words : List UInt64) (i : Nat) : Bool :=
  let word := words[i / 64]?.getD absent
  (word >>> (i % 64).toUInt64) &&& 1 == 0

private def firstFree (words : List UInt64) (start : Nat) : Option Nat :=
  ((List.range (words.length * 64 - start)).map (start + ·)).find? (pageFree words)

/-- Scan in ascending order and return the earliest complete run. -/
private def firstRun (selected : Nat → Bool) (need index count : Nat) :
    List Unit → Option Nat
  | [] => none
  | _ :: tail =>
    let next := if selected index then count + 1 else 0
    if next == need then some (index + 1 - need)
    else firstRun selected need (index + 1) next tail

private def shrink : Nat → UInt64 → UInt64 → UInt64 → UInt64
  | 0, word, _, _ => word
  | fuel + 1, word, pending, width =>
    if pending == 0 then word
    else if pending <= width then word &&& (word >>> (pending &&& 63))
    else
      let next := word &&& (word >>> (width &&& 63))
      if next == 0 then 0 else shrink fuel next (pending - width) (width * 2)

def findBitRange64 (word : UInt64) (need : Nat) : Nat :=
  let result := shrink 64 word (need.toUInt64 - 1) 1
  ((List.range 64).find? (fun i => (result >>> i.toUInt64) &&& 1 != 0)).getD 64

def find1 (words : List UInt64) (search : Nat) : UInt64 :=
  (firstFree words (search / 64 * 64)).map Nat.toUInt64 |>.getD absent

private def findN (words : List UInt64) (need search : Nat) : UInt64 × UInt64 :=
  let start := search / 64 * 64
  let index := firstRun (pageFree words) need start 0 (List.replicate (words.length * 64 - start) ())
  (index.map Nat.toUInt64 |>.getD absent, find1 words search)

def findSmallN := findN
def findLargeN := findN

def find (words : List UInt64) (need search : Nat) : UInt64 × UInt64 :=
  if need == 1 then (find1 words search, find1 words search)
  else if need <= 64 then findSmallN words need search
  else findLargeN words need search

def summarize (words : List UInt64) : UInt64 :=
  let (initial, best, tail) := (List.range (words.length * 64)).foldl (fun (initial, best, tail) i =>
    let next := if pageFree words i then tail + 1 else 0
    (if next == i + 1 then next else initial, max best next, next))
    (0, 0, 0)
  GoLean.Runtime.PackedPageSummary.packPallocSum initial.toUInt64 best.toUInt64 tail.toUInt64

theorem findBitRange64_sparse : findBitRange64 30 4 = 1 := rfl
theorem find1_block : find1 [0xffffffffffffffff, 0] 100 = 64 := rfl
theorem findSmallN_empty : findSmallN [] 2 0 = (absent, absent) := rfl
theorem findLargeN_empty : findLargeN [] 65 0 = (absent, absent) := rfl
theorem find_one (words : List UInt64) (search : Nat) :
    find words 1 search = (find1 words search, find1 words search) := rfl
theorem summarize_emptyWord : summarize [0] = 281475110928448 := rfl

end GoLean.Runtime.PageSearch
