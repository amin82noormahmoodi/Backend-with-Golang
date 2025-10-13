// Implementation of the game chat server as requested.
// - Case-insensitive player names (stored/checked by lowercase).
// - Each Map runs a FanOutMessages goroutine that broadcasts incoming messages to players in that map.
// - Players have a receive channel (buffered) returned by GetChannel.
// - SendMessage sends "Name says: msg" to the player's current map; the sender does NOT receive their own message.
// - Synchronization to avoid data races: Game.mu, Map.mu protect shared state.
// - Errors are created via errors.New(...) as requested.

package main

import (
	"errors"
	"strings"
	"sync"
)

type Message struct {
	SenderLower string
	Text        string
}

type Player struct {
	name  string
	m     *Map
	msgCh chan string
	mu    sync.RWMutex
}

type Map struct {
	id        int
	players   map[string]*Player
	broadcast chan Message
	mu        sync.RWMutex
}

type Game struct {
	maps    map[int]*Map
	players map[string]*Player
	mu      sync.RWMutex
}

func normalize(s string) string {
	return strings.ToLower(s)
}

func displayName(s string) string {
	if s == "" {
		return ""
	}
	s = strings.ToLower(s)
	r := []rune(s)
	r[0] = []rune(strings.ToUpper(string(r[0])))[0]
	return string(r)
}

func NewGame(mapIds []int) (*Game, error) {
	g := &Game{
		maps:    make(map[int]*Map),
		players: make(map[string]*Player),
	}
	for _, id := range mapIds {
		if id <= 0 {
			return nil, errors.New("invalid map id")
		}
		m := &Map{
			id:        id,
			players:   make(map[string]*Player),
			broadcast: make(chan Message, 200),
		}
		g.maps[id] = m
		go m.FanOutMessages()
	}
	return g, nil
}

func (g *Game) ConnectPlayer(name string) error {
	if name == "" {
		return errors.New("name empty")
	}
	l := normalize(name)
	g.mu.Lock()
	defer g.mu.Unlock()
	if _, ok := g.players[l]; ok {
		return errors.New("player already exists")
	}
	p := &Player{
		name:  name,
		msgCh: make(chan string, 200),
	}
	g.players[l] = p
	return nil
}

func (g *Game) GetPlayer(name string) (*Player, error) {
	l := normalize(name)
	g.mu.RLock()
	p, ok := g.players[l]
	g.mu.RUnlock()
	if !ok {
		return nil, errors.New("player not found")
	}
	return p, nil
}

func (g *Game) GetMap(mapId int) (*Map, error) {
	g.mu.RLock()
	m, ok := g.maps[mapId]
	g.mu.RUnlock()
	if !ok {
		return nil, errors.New("map not found")
	}
	return m, nil
}

func (g *Game) SwitchPlayerMap(name string, mapId int) error {
	l := normalize(name)
	g.mu.RLock()
	p, ok := g.players[l]
	g.mu.RUnlock()
	if !ok {
		return errors.New("player not found")
	}
	g.mu.RLock()
	m, ok := g.maps[mapId]
	g.mu.RUnlock()
	if !ok {
		return errors.New("map not found")
	}

	p.mu.RLock()
	if p.m != nil && p.m.id == mapId {
		p.mu.RUnlock()
		return errors.New("already in map")
	}
	p.mu.RUnlock()

	if p.m != nil {
		old := p.m
		old.mu.Lock()
		delete(old.players, l)
		old.mu.Unlock()
	}

	m.mu.Lock()
	m.players[l] = p
	m.mu.Unlock()

	p.mu.Lock()
	p.m = m
	p.mu.Unlock()
	return nil
}

func (m *Map) FanOutMessages() {
	for msg := range m.broadcast {
		m.mu.RLock()
		snapshot := make([]*Player, 0, len(m.players))
		for _, p := range m.players {
			snapshot = append(snapshot, p)
		}
		m.mu.RUnlock()

		for _, p := range snapshot {
			if normalize(p.name) == msg.SenderLower {
				continue
			}
			select {
			case p.msgCh <- msg.Text:
			default:
			}
		}
	}
}

func (p *Player) SendMessage(msg string) error {
	p.mu.RLock()
	m := p.m
	p.mu.RUnlock()
	if m == nil {
		return errors.New("player not in map")
	}
	text := displayName(p.name) + " says: " + msg
	message := Message{
		SenderLower: normalize(p.name),
		Text:        text,
	}
	select {
	case m.broadcast <- message:
		return nil
	default:
		return errors.New("map message queue full")
	}
}

func (p *Player) GetChannel() <-chan string {
	return p.msgCh
}

func (p *Player) GetName() string {
	return displayName(p.name)
}