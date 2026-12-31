package storage

import (
	"context"
	"database/sql/driver"
	"encoding/json"
	"fmt"
	"time"
)

type Color string

const (
	ColorBlue   Color = "blue"
	ColorRed    Color = "red"
	ColorYellow Color = "yellow"
	ColorGreen  Color = "green"
	ColorBlack  Color = "black"
	ColorPurple Color = "purple"
	ColorOrange Color = "orange"
	ColorPink   Color = "pink"
	ColorBronze Color = "bronze"
)

type DeviceTokenType string

const (
	DeviceTokenTypeSandbox    DeviceTokenType = "sdbx"
	DeviceTokenTypeProduction DeviceTokenType = "prod"
	DeviceTokenTypeFCM        DeviceTokenType = "fcm"
)

type UserType string

const (
	UserTypeBlank  UserType = "blank"  // Just created users receive this type
	UserTypeActive UserType = "active" // Users that has changed their username and are ready to play
)

type User struct {
	UserId          string
	Nickname        string
	Color           Color
	CreatedAt       time.Time
	DeviceToken     []byte
	DeviceTokenType DeviceTokenType
	LastIp          string
	Type            UserType
	Elo             int64
}

type Game struct {
	GameId      string
	SpectatorId string
	CreatedAt   time.Time
	ExpiresAt   time.Time
	FinishedAt  *time.Time
	Players     []Player
	GameResults *GameResults
}

type Player struct {
	UserId   string
	PlayerId string
	Color    Color
}

type SentNotification struct {
	ActiveGames int `json:"ag"`
	// UpdatedAt is when ActiveGames last changed or a reminder was last sent.
	UpdatedAt time.Time `json:"ua,omitzero"`
}

type UserNotificationState struct {
	DeviceToken      []byte
	DeviceTokenType  DeviceTokenType
	SentNotification SentNotification
}

type SentNotificationUpdater func(ctx context.Context, state UserNotificationState) (UserNotificationState, error)

type EloResultsPlayer struct {
	PlayerId string
	UserId   string
	OldElo   int64
	NewElo   int64
}

type EloResultsPair struct {
	LeftPlayerId    string
	RightPlayerId   string
	LeftPlayerElo   int64
	RightPlayerElo  int64
	LeftEloDelta    int64
	LeftPlayerScore float64
}

type EloResults struct {
	Pairs   []EloResultsPair
	Players []EloResultsPlayer
}

type EloHistoryEntry struct {
	FinishedAt time.Time
	OldElo     int64
	NewElo     int64
	Place      int64 // Starts from 1, 0 if unknown
	Tie        bool  // The place is shared with another player
}

type EloStateUser struct {
	UserId string
	Elo    int64
}

type EloUpdateState struct {
	Game  Game
	Users []EloStateUser
}

type EloUpdater func(ctx context.Context, state EloUpdateState) (EloResults, error)

func (sn *SentNotification) Value() (driver.Value, error) {
	return json.Marshal(sn)
}

func (sn *SentNotification) Scan(value interface{}) error {
	if value == nil {
		*sn = SentNotification{}
		return nil
	}

	b, ok := value.([]byte)
	if !ok {
		return fmt.Errorf("type assertion to []byte failed")
	}

	return json.Unmarshal(b, &sn)
}

type GameResults struct {
	Raw map[string]any
}

func (r *GameResults) Value() (driver.Value, error) {
	v, err := json.Marshal(r)
	if err != nil {
		return nil, fmt.Errorf("marshal GameResults failed: %v", err)
	}
	return v, nil
}

func (r *GameResults) Scan(value interface{}) error {
	if value == nil {
		*r = GameResults{}
		return nil
	}

	b, ok := value.([]byte)
	if !ok {
		return fmt.Errorf("type assertion to []byte failed")
	}

	return json.Unmarshal(b, r)
}

// place returns the place of the player in the game and whether it is shared with another player.
// Tied players get the same place, and the places after them are skipped: 1, 1, 3.
// The place is 0 if there are no pairs with the player.
func (er *EloResults) place(playerId string) (place int64, tie bool) {
	for _, pair := range er.Pairs {
		var score float64
		switch playerId {
		case pair.LeftPlayerId:
			score = pair.LeftPlayerScore
		case pair.RightPlayerId:
			score = 1 - pair.LeftPlayerScore
		default:
			continue
		}

		if place == 0 {
			place = 1
		}
		switch score {
		case 0:
			place++
		case 0.5:
			tie = true
		}
	}
	return place, tie
}

func (er *EloResults) Value() (driver.Value, error) {
	return json.Marshal(er)
}

func (er *EloResults) Scan(value interface{}) error {
	if value == nil {
		*er = EloResults{}
		return nil
	}

	b, ok := value.([]byte)
	if !ok {
		return fmt.Errorf("type assertion to []byte failed")
	}

	return json.Unmarshal(b, &er)
}
