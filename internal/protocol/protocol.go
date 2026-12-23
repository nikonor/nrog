package protocol

const Proto = 1

type Command struct {
	Kind string `json:"kind"`
	DX   int    `json:"dx,omitempty"`
	DY   int    `json:"dy,omitempty"`
	Item string `json:"item,omitempty"`
}

type Event struct {
	Kind   string `json:"kind"`
	Actor  string `json:"actor,omitempty"`
	Target string `json:"target,omitempty"`
	Item   string `json:"item,omitempty"`
	Amount int    `json:"amount,omitempty"`
}

type Position struct {
	X int `json:"x"`
	Y int `json:"y"`
}

type Tile struct {
	Feature  string   `json:"feature"`
	Visible  bool     `json:"visible"`
	Explored bool     `json:"explored"`
	Items    []string `json:"items,omitempty"`
}

type View struct {
	Width     int      `json:"width"`
	Height    int      `json:"height"`
	Tiles     []Tile   `json:"tiles"`
	Player    Position `json:"player"`
	HP        int      `json:"hp"`
	HPMax     int      `json:"hp_max"`
	Hunger    string   `json:"hunger"`
	Depth     int      `json:"depth"`
	Turn      int      `json:"turn"`
	Inventory []string `json:"inventory"`
	Flags     []string `json:"flags"`
}

type Response struct {
	Proto  int     `json:"proto"`
	Turn   int     `json:"turn"`
	View   View    `json:"view"`
	Events []Event `json:"events"`
}

type Session interface {
	Apply(cmd Command) (Response, error)
	Save() ([]byte, error)
}

type Engine interface {
	NewGame(seed int64, cfg Config) Session
	Load(save []byte) (Session, error)
}

type Transport interface {
	Do(cmd Command) (Response, error)
}

type LevelConfig struct {
	W int `json:"w"`
	H int `json:"h"`
}

type HungerConfig struct {
	Max    int `json:"max"`
	Start  int `json:"start"`
	Hungry int `json:"hungry"`
	Weak   int `json:"weak"`
}

type PitConfig struct {
	Damage     [2]int `json:"damage"`
	StuckTurns int    `json:"stuck_turns"`
}

type HPConfig struct {
	Start      int `json:"start"`
	RegenEvery int `json:"regen_every"`
}

type RationConfig struct {
	Nutrition int `json:"nutrition"`
}

type Config struct {
	Level    LevelConfig  `json:"level"`
	Hunger   HungerConfig `json:"hunger"`
	Pit      PitConfig    `json:"pit"`
	HP       HPConfig     `json:"hp"`
	Ration   RationConfig `json:"ration"`
	WinDepth int          `json:"win_depth"`
}
