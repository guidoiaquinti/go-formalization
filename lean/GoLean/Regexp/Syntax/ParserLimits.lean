namespace GoLean.Regexp.Syntax.ParserLimits

def maxHeight : Nat := 1000
def maxSize : Int := 134217728 / 40
def maxRunes : Nat := 134217728 / 4

structure Node where
  op : Nat
  runes : Nat := 0
  minimum : Int := 0
  maximum : Int := 0
  children : List Nat := []
  deriving Inhabited

abbrev Cache := Array Int

structure Parser where
  nodes : Array Node
  stack : List Nat
  numRegexp : Nat
  numRunes : Nat
  repeats : Int
  sizes : Option Cache
  heights : Option Cache

structure Outcome where
  state : Parser
  issue : String := ""

private def get (cache : Cache) (id : Nat) : Int := cache[id]?.getD 0

private def sizeAux (nodes : Array Node) : Nat → Cache → Nat → Bool → Int × Cache
  | 0, cache, _, _ => (0, cache)
  | fuel+1, cache, id, force =>
    let stored := get cache id
    if !force && stored != 0 then (stored, cache)
    else
      let n := nodes[id]!
      let walk cache id := sizeAux nodes fuel cache id false
      let unary := fun weight => let (x, next) := walk cache (n.children.head?.getD 0); (weight+x, next)
      let (raw, updated) : Int × Cache := match n.op with
        | 3 => (n.runes, cache)
        | 13 | 14 => unary 2
        | 15 | 16 => unary 1
        | 18 | 19 =>
          let initial : Int := if n.op == 19 then n.children.length - 1 else 0
          n.children.foldl (fun (sum, acc) child =>
            let (size, next) := walk acc child
            (sum + size, next)) (initial, cache)
        | 17 =>
          let (x, next) := walk cache (n.children.head?.getD 0)
          if n.maximum == -1 then
            (if n.minimum == 0 then 2+x else 1+n.minimum*x, next)
          else (n.maximum*x + n.maximum - n.minimum, next)
        | _ => (1, cache)
      let result := max 1 raw
      (result, updated.set! id result)

private def heightAux (nodes : Array Node) : Nat → Cache → Nat → Bool → Int × Cache
  | 0, cache, _, _ => (0, cache)
  | fuel+1, cache, id, force =>
    let stored := get cache id
    if !force && stored != 0 then (stored, cache)
    else
      let (height, updated) := nodes[id]!.children.foldl (fun (height, acc) child =>
        let (h, next) := heightAux nodes fuel acc child false
        (max height (h+1), next)) (1, cache)
      (height, updated.set! id height)

private def fresh (nodes : Array Node) : Cache := Array.replicate nodes.size 0

def calcSize (s : Parser) (id : Nat) (force : Bool) : Int × Parser :=
  let (size, sizes) := sizeAux s.nodes (s.nodes.size+1) (s.sizes.getD (fresh s.nodes)) id force
  (size, { s with sizes := some sizes })

def calcHeight (s : Parser) (id : Nat) (force : Bool) : Int × Parser :=
  let (height, heights) := heightAux s.nodes (s.nodes.size+1) (s.heights.getD (fresh s.nodes)) id force
  (height, { s with heights := some heights })

private def sizeChecked (s : Parser) (id : Nat) : Outcome :=
  let (size, next) := calcSize s id true
  ⟨next, if size > maxSize then "expression too large" else ""⟩

private def heightChecked (s : Parser) (id : Nat) : Outcome :=
  let (height, next) := calcHeight s id true
  ⟨next, if height > maxHeight then "expression nests too deeply" else ""⟩

private def fill (check : Parser → Nat → Outcome) (s : Parser) (ids : List Nat) : Outcome :=
  ids.foldl (fun current id => if current.issue.isEmpty then check current.state id else current) ⟨s, ""⟩

def checkSize (s : Parser) (id : Nat) : Outcome :=
  if s.sizes.isSome then sizeChecked s id
  else
    let previous := if s.repeats == 0 then 1 else s.repeats
    let n := s.nodes[id]!
    let factor := max 1 (if n.maximum == -1 then n.minimum else n.maximum)
    let repeats := if n.op == 17 then min maxSize (factor * previous) else previous
    let next := { s with repeats }
    if Int.ofNat s.numRegexp < maxSize/repeats then ⟨next, ""⟩
    else
      let check := fill sizeChecked { next with sizes := some (fresh s.nodes) } s.stack
      if check.issue.isEmpty then sizeChecked check.state id else check

def checkHeight (s : Parser) (id : Nat) : Outcome :=
  if s.numRegexp < maxHeight then ⟨s, ""⟩
  else if s.heights.isSome then heightChecked s id
  else
    let check := fill heightChecked { s with heights := some (fresh s.nodes) } s.stack
    if check.issue.isEmpty then heightChecked check.state id else check

def checkLimits (s : Parser) (id : Nat) : Outcome :=
  if s.numRunes > maxRunes then ⟨s, "expression too large"⟩
  else
    let size := checkSize s id
    if size.issue.isEmpty then checkHeight size.state id else size

theorem calcSize_usesCache (s : Parser) (id : Nat) (cache : Cache)
    (existing : s.sizes = some cache) (stored : get cache id ≠ 0) :
    (calcSize s id false).1 = get cache id := by
  simp [calcSize, sizeAux, existing, stored]

theorem calcHeight_usesCache (s : Parser) (id : Nat) (cache : Cache)
    (existing : s.heights = some cache) (stored : get cache id ≠ 0) :
    (calcHeight s id false).1 = get cache id := by
  simp [calcHeight, heightAux, existing, stored]

theorem checkSize_populated (s : Parser) (id : Nat) (cached : s.sizes.isSome) :
    checkSize s id = sizeChecked s id := by simp [checkSize, cached]

theorem checkHeight_belowLimit (s : Parser) (id : Nat) (low : s.numRegexp < maxHeight) :
    (checkHeight s id).issue = "" := by simp [checkHeight, low]

theorem checkLimits_runes (s : Parser) (id : Nat) (large : s.numRunes > maxRunes) :
    (checkLimits s id).issue = "expression too large" := by simp [checkLimits, large]

end GoLean.Regexp.Syntax.ParserLimits
