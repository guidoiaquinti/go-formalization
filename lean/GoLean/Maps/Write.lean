namespace GoLean.Maps.Write

abbrev Entries := List (Int × Int)

def assign (entries : Entries) (key value : Int) : Entries :=
  (key, value) :: entries.filter (fun entry => entry.1 != key)

def insert : Option Entries → Entries → Bool → Option Entries × Bool
  | dst, [], fails => (dst, fails)
  | none, _ :: _, _ => (none, true)
  | some dst, (key, value) :: rest, fails =>
    insert (some (assign dst key value)) rest fails

def copy (dst : Option Entries) (src : Entries) : Option Entries × Bool :=
  insert dst src false

def collect (src : Entries) (fails : Bool) : Option Entries × Bool :=
  insert (some []) src fails

theorem insert_empty (dst : Option Entries) (fails : Bool) :
    insert dst [] fails = (dst, fails) := rfl

theorem insert_nil (head : Int × Int) (rest : Entries) (fails : Bool) :
    insert none (head :: rest) fails = (none, true) := by cases head <;> rfl

theorem insert_step (dst rest : Entries) (key value : Int) (fails : Bool) :
    insert (some dst) ((key, value) :: rest) fails =
      insert (some (assign dst key value)) rest fails := rfl

theorem copy_empty (dst : Option Entries) : copy dst [] = (dst, false) := by
  cases dst <;> rfl

theorem copy_cons (dst rest : Entries) (key value : Int) :
    copy (some dst) ((key, value) :: rest) = copy (some (assign dst key value)) rest := rfl

theorem collect_empty : collect [] false = (some [], false) := rfl

theorem collect_insert (src : Entries) (fails : Bool) :
    collect src fails = insert (some []) src fails := rfl

theorem insert_overwrite_twice (dst : Entries) (key first last : Int) :
    insert (some dst) [(key, first), (key, last)] false =
      (some ((key, last) :: dst.filter (fun entry => entry.1 != key)), false) := by
  simp [insert, assign, List.filter_filter]

theorem copy_nil (head : Int × Int) (rest : Entries) :
    copy none (head :: rest) = (none, true) := by cases head <;> rfl

theorem collect_lastWrite (key first last : Int) :
    collect [(key, first), (key, last)] false = (some [(key, last)], false) := by
  simpa [collect] using insert_overwrite_twice [] key first last

end GoLean.Maps.Write
