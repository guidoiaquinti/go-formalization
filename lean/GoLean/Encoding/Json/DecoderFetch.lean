namespace GoLean.Encoding.Json

/-- Reader steps supply bytes actually returned and an optional error.
An exhausted script represents a reader returning EOF. -/
def fetchRead : List (List Nat × Option String) → String × List Nat
  | [] => ("unexpected-eof", [])
  | (bytes, err) :: rest =>
    if !bytes.isEmpty then ("ok", bytes)
    else match err with
      | none => fetchRead rest
      | some "eof" => ("unexpected-eof", [])
      | some cause => (cause, [])

/-- Go 1.27.0 encoding/json/jsontext/decode.go:175–253.
General reader branch, excluding name-buffer bookkeeping. Inputs satisfy
start ≤ ending ≤ buffer length ≤ capacity. Reader steps fit available space. -/
def decoderFetch (buffer : List Nat) (capacity base start ending : Nat)
    (reads : List (List Nat × Option String)) : String × Nat × Nat × Nat × List Nat :=
  let cap := if capacity == 0 then 64 else capacity
  let grow := (cap <= 2048 && cap < (base + ending) / 2) ||
    (start == 0 && buffer.length >= 3 * cap / 4)
  let (status, bytes) := fetchRead reads
  (status, if grow then 2 * cap else cap, base + start, ending - start,
    buffer.drop start ++ bytes)

theorem decoderFetch_dataWins (buffer : List Nat) (capacity base start ending byte : Nat)
    (err : String) :
    (decoderFetch buffer capacity base start ending
        [([], none), ([byte], some err)]).1 = "ok" := rfl

theorem decoderFetch_eofPreservesAbsoluteEnd (buffer : List Nat)
    (capacity base start ending : Nat) (valid : start ≤ ending) :
    let result := decoderFetch buffer capacity base start ending [([], some "eof")]
    result.1 = "unexpected-eof" ∧ result.2.2.1 + result.2.2.2.1 = base + ending := by
  refine ⟨rfl, ?_⟩
  change base + start + (ending - start) = base + ending
  rw [Nat.add_assoc, Nat.add_sub_of_le valid]

end GoLean.Encoding.Json
