namespace GoLean.Unique

structure ChainEntry where
  identity : Nat
  key : Option Int
  weakIdentity : Nat

/-- Go 1.27.0 unique/canonmap.go:329–339. The weak snapshot contains
the live key, if any, at the time the chain is observed. -/
def entryLookup (chain : List ChainEntry) (key : Int) : Option ChainEntry :=
  chain.find? (fun e => e.key == some key)

def hasWeakPointer (chain : List ChainEntry) (identity : Nat) : Bool :=
  chain.any (fun e => e.weakIdentity == identity)

def entryPrune (chain : List ChainEntry) : List ChainEntry :=
  chain.filter (fun e => e.key.isSome)

inductive CanonNode where
  | entry (chain : List ChainEntry)
  | indirect (children : List (Nat × CanonNode))

def newCanonMap : CanonNode := .indirect []

/-- Go 1.27.0 unique/canonmap.go:37–56, with a supplied hash.
None is the exhausted-hash panic, and some none is a lookup miss. -/
def canonLoad (root : CanonNode) (hash : Nat) (key : Int) :
    Nat → Option (Option ChainEntry)
  | 0 => none
  | depth+1 =>
    match root with
    | .entry chain => some (entryLookup chain key)
    | .indirect children =>
      let slot := (hash >>> (4*depth)) % 16
      match children.find? (fun (i,_) => i == slot) with
      | none => some none
      | some (_, .entry chain) => some (entryLookup chain key)
      | some (_, .indirect children) => canonLoad (.indirect children) hash key depth

theorem entryLookup_empty (key : Int) : entryLookup [] key = none := rfl
theorem hasWeakPointer_empty (id : Nat) : hasWeakPointer [] id = false := rfl
theorem entryPrune_empty : entryPrune [] = [] := rfl
theorem newCanonMap_empty : newCanonMap = .indirect [] := rfl
theorem canonLoad_empty (hash : Nat) (key : Int) :
    canonLoad newCanonMap hash key 16 = some none := rfl

end GoLean.Unique
