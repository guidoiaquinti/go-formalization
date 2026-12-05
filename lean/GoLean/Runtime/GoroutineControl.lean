namespace GoLean.Runtime.GoroutineControl

/-- Observable projection of Go 1.27.0 runtime/proc.go:397–404.
An ordinary yielding call resumes at its continuation. -/
def gosched (before after : List String) : List String := before ++ after

/-- Observable projection of Go 1.27.0 runtime/panic.go:676–698.
Already registered defers are supplied in deepest-frame-first order, in
registration order within each frame. Each records that recover returns nil.
The continuation is discarded. -/
def goexit (before : List String) (defers : List (List String)) (_after : List String) :
    List String :=
  before ++ defers.flatMap (fun frame => frame.reverse.map (· ++ ":nil"))

theorem gosched_continuation (after : List String) :
    gosched [] after = after := rfl

theorem goexit_discards_continuation (before after : List String) (defers : List (List String)) :
    goexit before defers after = goexit before defers [] := rfl

theorem goexit_two_defers (first second : String) :
    goexit [] [[first, second]] [] = [second ++ ":nil", first ++ ":nil"] := by simp [goexit]

end GoLean.Runtime.GoroutineControl
