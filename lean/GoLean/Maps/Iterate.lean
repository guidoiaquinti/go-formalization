namespace GoLean.Maps.Iterate

/-- Entries are supplied in an arbitrary permissible iteration order. -/
def all (entries : List (K × V)) (limit : Nat) : List (K × V) :=
  entries.take limit

def keys (entries : List (K × V)) (limit : Nat) : List K :=
  (all entries limit).map Prod.fst

def values (entries : List (K × V)) (limit : Nat) : List V :=
  (all entries limit).map Prod.snd

theorem all_stops (entries : List (K × V)) (limit : Nat) :
    (all entries limit).length = min limit entries.length := List.length_take

theorem all_complete (entries : List (K × V)) (limit : Nat) (h : entries.length ≤ limit) :
    all entries limit = entries := List.take_of_length_le h

theorem keys_projection (entries : List (K × V)) (limit : Nat) :
    keys entries limit = (entries.map Prod.fst).take limit := by
  simp [keys, all, List.map_take]

theorem values_projection (entries : List (K × V)) (limit : Nat) :
    values entries limit = (entries.map Prod.snd).take limit := by
  simp [values, all, List.map_take]

theorem all_prefix (first suffix : List (K × V)) :
    all (first ++ suffix) first.length = first := by
  simp [all]

end GoLean.Maps.Iterate
