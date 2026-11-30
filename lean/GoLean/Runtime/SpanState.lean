namespace GoLean.Runtime.SpanState

-- Go 1.27.0 src/runtime/mheap.go:384–419. None is the nil receiver.
def get (box : Option UInt8) : Option UInt8 := box

def set (box : Option UInt8) (value : UInt8) : Option UInt8 :=
  box.map fun _ => value

theorem get_after_set (old value : UInt8) : get (set (some old) value) = some value := rfl

theorem set_nil (value : UInt8) : set none value = none := rfl

end GoLean.Runtime.SpanState
