namespace GoLean.Text.Template.Parse

abbrev ChainBuilder := Option (List Nat)
abbrev ChainWriteResult := Bool × ChainBuilder
abbrev ChainChildWrite := ChainBuilder → ChainWriteResult

structure ChainRender where
  pipe : Bool
  fields : List (List Nat)
  child : ChainChildWrite

private def writeChainBytes (bytes : List Nat) (state : ChainWriteResult) : ChainWriteResult :=
  match state with
  | (true, some initial) => (true, some (initial ++ bytes))
  | (_, buffer) => (false, buffer)

private def writeChainFields : List (List Nat) → ChainWriteResult → ChainWriteResult
  | [], state => state
  | field :: rest, state =>
      writeChainFields rest (writeChainBytes field (writeChainBytes [46] state))

/-- Go 1.27.0, src/text/template/parse/node.go:562–573.
The dynamic pipe type adds parentheses around exactly one delegated call.
Failure keeps the buffer contents already written. -/
def chainWriteTo (node : Option ChainRender) (builder : ChainBuilder) : ChainWriteResult :=
  match node with
  | none => (false, builder)
  | some chain =>
    let before := if chain.pipe then writeChainBytes [40] (true, builder) else (true, builder)
    let middle := if before.1 then chain.child before.2 else before
    let after := if chain.pipe then writeChainBytes [41] middle else middle
    writeChainFields chain.fields after

/-- Go 1.27.0, src/text/template/parse/node.go:556–560.
The private builder starts empty and its bytes are returned on success. -/
def chainString (node : Option ChainRender) : Option (List Nat) :=
  let written := chainWriteTo node (some [])
  if written.1 then written.2 else none

private theorem writeChainFields_success (fields : List (List Nat)) (prefixBytes : List Nat) :
    writeChainFields fields (true, some prefixBytes) =
      (true, some (prefixBytes ++ fields.flatMap (fun field => 46 :: field))) := by
  induction fields generalizing prefixBytes with
  | nil => simp [writeChainFields]
  | cons field rest ih =>
    simp [writeChainFields, writeChainBytes, ih, List.append_assoc]

private theorem writeChainFields_failure (fields : List (List Nat)) (buffer : ChainBuilder) :
    writeChainFields fields (false, buffer) = (false, buffer) := by
  induction fields with
  | nil => rfl
  | cons field rest ih => simpa [writeChainFields, writeChainBytes] using ih

theorem chainWriteTo_success (pipe : Bool) (fields : List (List Nat)) (child : ChainChildWrite)
    (initial output : List Nat)
    (delegated : child (some (initial ++ if pipe then [40] else [])) = (true, some output)) :
    chainWriteTo (some ⟨pipe, fields, child⟩) (some initial) =
      (true, some (output ++ (if pipe then [41] else []) ++ fields.flatMap (fun field => 46 :: field))) := by
  cases pipe <;> simp [chainWriteTo, writeChainBytes] at delegated ⊢
  · rw [delegated]
    exact writeChainFields_success fields output
  · rw [delegated]
    change writeChainFields fields (true, some (output ++ [41])) = _
    rw [writeChainFields_success, List.append_assoc]
    rfl

theorem chainWriteTo_delegateFailure (pipe : Bool) (fields : List (List Nat)) (child : ChainChildWrite)
    (initial output : List Nat)
    (delegated : child (some (initial ++ if pipe then [40] else [])) = (false, some output)) :
    chainWriteTo (some ⟨pipe, fields, child⟩) (some initial) = (false, some output) := by
  cases pipe <;> simp [chainWriteTo, writeChainBytes] at delegated ⊢
  · rw [delegated]
    exact writeChainFields_failure fields (some output)
  · rw [delegated]
    exact writeChainFields_failure fields (some output)

theorem chainWriteTo_nilReceiver (builder : ChainBuilder) :
    chainWriteTo none builder = (false, builder) := rfl

theorem chainWriteTo_nilPipeBuilder (fields : List (List Nat)) (child : ChainChildWrite) :
    chainWriteTo (some ⟨true, fields, child⟩) none = (false, none) :=
  writeChainFields_failure fields none

theorem chainString_spec (node : Option ChainRender) :
    chainString node = if (chainWriteTo node (some [])).1 then
      (chainWriteTo node (some [])).2 else none := rfl

theorem chainString_success (pipe : Bool) (fields : List (List Nat)) (child : ChainChildWrite)
    (output : List Nat)
    (delegated : child (some (if pipe then [40] else [])) = (true, some output)) :
    chainString (some ⟨pipe, fields, child⟩) =
      some (output ++ (if pipe then [41] else []) ++ fields.flatMap (fun field => 46 :: field)) := by
  unfold chainString
  rw [chainWriteTo_success pipe fields child [] output (by simpa using delegated)]
  rfl

end GoLean.Text.Template.Parse
