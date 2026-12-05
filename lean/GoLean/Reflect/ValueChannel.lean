namespace GoLean.Reflect

structure ChannelState where
  kind : Nat
  capacity : Nat
  queue : List Nat
  nil : Bool
  closed : Bool
  direction : Nat
  hidden : Bool

structure ChannelResult where
  output : String
  queue : List Nat
  closed : Bool

private def answer (s : ChannelState) (out : String) : ChannelResult :=
  ⟨out,s.queue,s.closed⟩

private def requireChannel (s : ChannelState) : Option String :=
  if s.kind != 18 then some s!"!kind{s.kind}"
  else if s.hidden then some "!readonly" else none

private def recvReady (s : ChannelState) : Bool := !s.nil && (!s.queue.isEmpty || s.closed)
private def sendReady (s : ChannelState) : Bool := !s.nil && (s.closed || s.queue.length < s.capacity)

/-- Go 1.27.0, reflect/value.go:2103–2132 and 2476–2481.
Blocking cases without a possible peer or buffered result are omitted. -/
def valueRecv (s : ChannelState) (nonblocking : Bool) : ChannelResult :=
  if let some e := requireChannel s then answer s e
  else if s.direction == 2 then answer s "!recv-direction"
  else if !recvReady s then answer s (if nonblocking then "-:false" else "skip")
  else match s.queue with
    | [] => answer s "0:false"
    | head :: tail => ⟨s!"{head}:true",tail,s.closed⟩

def valueTryRecv (s : ChannelState) : ChannelResult := valueRecv s true

private def sendError (s : ChannelState) (mode : Nat) : Option String :=
  if s.direction == 1 then some "!send-direction"
  else if mode == 1 then some "!readonly" else if mode == 2 then some "!type"
  else if mode == 3 then some "!kind0" else none

/-- Go 1.27.0, reflect/value.go:2136–2159 and 2486–2490. -/
def valueSend (s : ChannelState) (mode : Nat) (nonblocking : Bool) : ChannelResult :=
  if let some e := requireChannel s then answer s e
  else if let some e := sendError s mode then answer s e
  else if s.closed then answer s "!send-closed"
  else if !sendReady s then answer s (if nonblocking then "false" else "skip")
  else ⟨if nonblocking then "true" else "ok",s.queue ++ [70],false⟩

def valueTrySend (s : ChannelState) (mode : Nat) : ChannelResult := valueSend s mode true

/-- Go 1.27.0, reflect/value.go:1182–1191. -/
def valueClose (s : ChannelState) : ChannelResult :=
  if let some e := requireChannel s then answer s e
  else if s.direction == 1 then answer s "!close-direction"
  else if s.nil then answer s "!close-nil"
  else if s.closed then answer s "!close-closed" else ⟨"ok",s.queue,true⟩

/-- Go 1.27.0, reflect/value.go:2952–3072. A profile has at most one
channel case plus optional default, except for explicit validation profiles. -/
def selectChannel (s : ChannelState) (mode shape : Nat) : ChannelResult :=
  if shape == 6 then answer s "!duplicate-default"
  else if shape == 7 then answer s "!invalid-dir"
  else if shape == 8 then answer s "!recv-send-field"
  else if shape == 9 then answer s "!default-chan"
  else
    let isRecv := [0,2,4].contains shape
    let hasDefault := shape < 4
    let channelIndex : Nat := if shape == 2 || shape == 3 then 1 else 0
    if s.kind == 0 then
      answer s (if hasDefault then s!"{1-channelIndex}:-:false" else "skip")
    else if let some e := requireChannel s then answer s e
    else if isRecv && s.direction == 2 then answer s "!select-recv-dir"
    else if !isRecv && s.direction == 1 then answer s "!select-send-dir"
    else if !isRecv && mode != 0 then
      answer s (if mode == 3 then "!missing-send" else if mode == 1 then "!readonly" else "!type")
    else if !(if isRecv then recvReady s else sendReady s) then
      answer s (if hasDefault then s!"{1-channelIndex}:-:false" else "skip")
    else if isRecv then
      let r := valueRecv s true
      {r with output := s!"{channelIndex}:{r.output}"}
    else if s.closed then answer s "!send-closed"
    else ⟨s!"{channelIndex}:-:false",s.queue ++ [70],false⟩

private def invalid : ChannelState := ⟨0,0,[],false,false,0,false⟩
theorem valueRecv_invalid : (valueRecv invalid false).output = "!kind0" := rfl
theorem valueTryRecv_invalid : (valueTryRecv invalid).output = "!kind0" := rfl
theorem valueSend_invalid (m : Nat) : (valueSend invalid m false).output = "!kind0" := rfl
theorem valueTrySend_invalid (m : Nat) : (valueTrySend invalid m).output = "!kind0" := rfl
theorem valueClose_invalid : (valueClose invalid).output = "!kind0" := rfl
theorem selectChannel_invalidDir (s : ChannelState) (m : Nat) : (selectChannel s m 7).output = "!invalid-dir" := rfl

end GoLean.Reflect
