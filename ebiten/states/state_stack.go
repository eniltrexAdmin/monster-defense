package states

import (
	"canon-tower-defense/debug"

	"github.com/hajimehoshi/ebiten/v2"
)

// State is coupled to Ebiten.
type State interface {
	Update(stack *StateStack, keys []ebiten.Key) error
	Draw(screen *ebiten.Image)
	Debug() string
	//Init()// TODO we can add init/enter/and exit or others.
}

type StateFactory interface {
	Create(stateName string, params ...any) State
}

const BattleStateName string = "BattleState"
const LevelSelectionStateName string = "LevelSelectionState"
const ShopStateName string = "ShopState"
const ConfirmStateName string = "ConfirmState"

type StateStack struct {
	states       []State
	StateFactory StateFactory
}

func NewStateStack(factory StateFactory) StateStack {
	return StateStack{
		states:       []State{},
		StateFactory: factory,
	}
}

func (s *StateStack) Update(keys []ebiten.Key) error {
	lastState := s.states[len(s.states)-1]
	return lastState.Update(s, keys)
}

func (s *StateStack) Draw(screen *ebiten.Image) {
	for _, state := range s.states {
		//fmt.Printf("Drawing: %s\n", state.Debug())
		state.Draw(screen)
	}
}

func (s *StateStack) Push(state State) {
	s.states = append(s.states, state)
	s.Debug()
}

func (s *StateStack) Pop() {
	// there's always at least one state.
	if len(s.states) == 1 {
		return
	}
	s.states = s.states[:len(s.states)-1]
	s.Debug()
}

func (s *StateStack) Switch(state State) {
	// This function should take care of init(). It should call the init() function in a go subroutine
	// and draw the loading screen until it's not finished. (or create a loading state that does all the
	// img, _, err := image.Decode(bytes.NewReader(images.Tiles_png))
	//

	s.states[len(s.states)-1] = state
	s.Debug()
}

func (s *StateStack) Clear() {
	s.states = []State{}
}

func (s *StateStack) Debug() {
	if !debug.Enabled {
		return
	}
	debug.Printf("Debug:---")
	for position, state := range s.states {
		debug.Printf("Pos: %d: %s", position, state.Debug())
	}
	debug.Printf("====")
}
