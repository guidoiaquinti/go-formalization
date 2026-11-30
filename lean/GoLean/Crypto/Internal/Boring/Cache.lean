namespace GoLean.Crypto.Internal.Boring.Cache

abbrev Entries := List (Nat × Nat)

structure Cache where
  generation : Nat := 0
  tableID : Nat := 0
  entries : Entries := []
  registered : Bool := false
  deriving DecidableEq

def registerCache (cache : Cache) : Cache := { cache with registered := true }

-- The runtime registration target is the cache's table slot.
def register (cache : Cache) : Cache := registerCache cache

def clear (cache : Cache) : Cache := { cache with tableID := 0, entries := [] }

def collect (cache : Cache) : Cache := if cache.registered then clear cache else cache

def table (cache : Cache) : Cache :=
  if cache.tableID == 0 then
    { cache with generation := cache.generation + 1, tableID := cache.generation + 1 }
  else cache

def get (cache : Cache) (key : Nat) : Cache × Nat :=
  let live := table cache
  (live, ((live.entries.find? (fun entry => entry.1 == key)).map Prod.snd).getD 0)

-- Keys in each modeled scenario share the same bucket. A zero value is
-- represented by a present association with a nil value, or by a miss.
def put (cache : Cache) (key value : Nat) : Cache :=
  let live := table cache
  let entries := if live.entries.any (fun entry => entry.1 == key) then
      live.entries.map (fun entry => if entry.1 == key then (key, value) else entry)
    else if live.entries.length ≥ 1000 then [(key, value)]
    else (key, value) :: live.entries
  { live with entries }

theorem registerCache_marks (c : Cache) : (registerCache c).registered = true := rfl
theorem register_marks (c : Cache) : (register c).registered = true := rfl
theorem clear_empties (c : Cache) : (clear c).entries = [] := rfl
theorem table_keepsLive (c : Cache) (h : c.tableID ≠ 0) : table c = c := by
  simp [table, h]
theorem get_empty (key : Nat) : (get {} key).2 = 0 := rfl
theorem put_empty (key value : Nat) : (put {} key value).entries = [(key, value)] := rfl

end GoLean.Crypto.Internal.Boring.Cache
