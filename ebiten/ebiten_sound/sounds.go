package ebiten_sound

import (
	"bytes"
	"canon-tower-defense/ebiten/assets"
	"canon-tower-defense/ebiten/constants"
	"github.com/hajimehoshi/ebiten/v2/audio"
	"github.com/hajimehoshi/ebiten/v2/audio/wav"
	"io"
	"log"
	"time"
)

type Sound int

const (
	MonsterHit Sound = iota
	MonsterDie
	BossDie
	IceMonsterDie
	FireCanon
	GameOver
	Victory
	SelectLevel
	HoverLevel
	soundCount
)

// minGap: a new play of the same sound within this time is skipped (e.g. several bullets hitting in the same frame).
const minGap = 50 * time.Millisecond

type soundDef struct {
	wav []byte
	// maxVoices is how many copies of the same sound can play at once.
	// When the limit is reached, the oldest copy is restarted instead of creating a new one.
	maxVoices int
}

var defs = [soundCount]soundDef{
	MonsterHit:    {assets.MonsterHitSound, 3},
	MonsterDie:    {assets.MonsterDieSound, 3},
	BossDie:       {assets.BossDieSound, 1},
	IceMonsterDie: {assets.IceMonsterDeath, 2},
	FireCanon:     {assets.FireCanon, 2},
	GameOver:      {assets.GameOverSound, 1},
	Victory:       {assets.VictorySound, 1},
	SelectLevel:   {assets.SelectSound, 1},
	HoverLevel:    {assets.LevelHoverSound, 1},
}

type soundState struct {
	pcm       []byte // decoded once, at the audio context sample rate
	voices    []*audio.Player
	lastStart time.Time
}

var sounds [soundCount]soundState

// Load decodes every sound once. Call it at startup so no decoding happens during gameplay.
func Load() {
	for s := Sound(0); s < soundCount; s++ {
		decode(s)
	}
}

func decode(s Sound) []byte {
	st := &sounds[s]
	if st.pcm != nil {
		return st.pcm
	}
	stream, err := wav.DecodeWithSampleRate(constants.AudioContext.SampleRate(), bytes.NewReader(defs[s].wav))
	if err != nil {
		log.Fatal(err)
	}
	pcm, err := io.ReadAll(stream)
	if err != nil {
		log.Fatal(err)
	}
	st.pcm = pcm
	return pcm
}

// Play starts the sound from the beginning.
func Play(s Sound) {
	st := &sounds[s]
	pcm := decode(s)

	now := time.Now()
	if now.Sub(st.lastStart) < minGap {
		return
	}
	st.lastStart = now

	// drop copies that already finished
	active := st.voices[:0]
	for _, p := range st.voices {
		if p.IsPlaying() {
			active = append(active, p)
		} else {
			_ = p.Close()
		}
	}
	st.voices = active

	if len(st.voices) >= defs[s].maxVoices {
		oldest := st.voices[0]
		_ = oldest.Rewind()
		oldest.Play()
		st.voices = append(st.voices[1:], oldest)
		return
	}

	p := constants.AudioContext.NewPlayerFromBytes(pcm)
	p.Play()
	st.voices = append(st.voices, p)
}
