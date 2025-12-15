package state

type AddVoiceStep int

const (
	StepIdle AddVoiceStep = iota
	StepWaitingForTitle
	StepWaitingForVoice
)

type AddVoiceState struct {
	Step  AddVoiceStep
	Title string
}

type AddVoiceFSM struct {
	states map[int64]*AddVoiceState
}

func NewAddVoiceFSM() *AddVoiceFSM {
	return &AddVoiceFSM{
		states: make(map[int64]*AddVoiceState),
	}
}

func (f *AddVoiceFSM) Start(userID int64) {
	f.states[userID] = &AddVoiceState{
		Step: StepWaitingForTitle,
	}
}

func (f *AddVoiceFSM) Get(userID int64) (*AddVoiceState, bool) {
	state, ok := f.states[userID]
	return state, ok
}

func (f *AddVoiceFSM) Finish(userID int64) {
	delete(f.states, userID)
}
