namespace GoLean.Go.Token

structure FileSetStateEntry where
  id : Nat
  name : String
  base : Int
  size : Int
  lines : Option (List Int)
  info : Option (List (Int × String × Int × Int))
  deriving Repr, BEq

structure FileSetState where
  base : Int
  files : List FileSetStateEntry
  cache : Option FileSetStateEntry

def fileSetAddExistingFiles (state : FileSetState) (files : List FileSetStateEntry) :
    FileSetState :=
  files.foldl (fun s entry =>
    let entries := if s.files.any (fun f => f.id == entry.id) then s.files
      else (entry :: s.files).mergeSort (fun a b => a.base ≤ b.base)
    {s with base := max s.base (entry.base + entry.size + 1), files := entries}) state

def fileSetRead (state : FileSetState) (decoded : Except String (Int × List FileSetStateEntry)) :
    Except String FileSetState :=
  decoded.map fun (base, files) =>
    let updated := fileSetAddExistingFiles state files
    {updated with base := base, cache := none}

def fileSetWrite {Result : Type} (state : FileSetState)
    (encode : (Int × List FileSetStateEntry) → Result) : Result :=
  encode (state.base, state.files)

def fileSetFilePrivate (state : FileSetState) (pos : Int) :
    Option FileSetStateEntry × FileSetState :=
  let contains (f : FileSetStateEntry) := decide (f.base ≤ pos ∧ pos ≤ f.base + f.size)
  match state.cache.filter contains with
  | some entry => (some entry, state)
  | none => match state.files.find? contains with
    | none => (none, state)
    | some entry => (some entry, {state with cache := some entry})

theorem fileSetAddExistingFiles_empty (state : FileSetState) :
    fileSetAddExistingFiles state [] = state := rfl

theorem fileSetRead_decodeError (state : FileSetState) (message : String) :
    fileSetRead state (.error message) = .error message := rfl

theorem fileSetWrite_encoderError (state : FileSetState) (message : String) :
    fileSetWrite state (fun _ => (Except.error message : Except String Unit)) = .error message := rfl

theorem fileSetWrite_snapshot (state : FileSetState) :
    fileSetWrite state id = (state.base, state.files) := rfl

theorem fileSetRead_resetsCache (state : FileSetState) (base : Int)
    (files : List FileSetStateEntry) :
    (fileSetRead state (.ok (base, files))).map (fun updated => (updated.base, updated.cache)) =
      .ok (base, none) := rfl

theorem fileSetFilePrivate_empty (base pos : Int) :
    fileSetFilePrivate ⟨base, [], none⟩ pos = (none, ⟨base, [], none⟩) := rfl

end GoLean.Go.Token
