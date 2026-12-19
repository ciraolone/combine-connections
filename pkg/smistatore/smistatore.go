package smistatore

import (
	"errors"
	"math"
	"sync"
	"time"
)

var ErrNessunaLineaAttiva = errors.New("smistatore: nessuna linea disponibile al momento")

type ModalitaLinea string

const (
	ModalitaAttiva  ModalitaLinea = "attiva"
	ModalitaRiserva ModalitaLinea = "riserva"
	ModalitaSpenta  ModalitaLinea = "spenta"
)

type ConfigLinea struct {
	NomeScheda      string
	Modalita        ModalitaLinea
	MaxMbps         float64
	LimiteMB        uint64
	ScadenzaBattito time.Duration
}

type StatoLinea struct {
	Cfg            ConfigLinea
	Viva           bool
	SRTT           time.Duration
	UltimoBattito  time.Time
	ByteInVolo     int64
	ByteTotali     uint64
	EpisodiCaduta  []time.Time
	PausaFinoA     time.Time
	UltimoEpisodio time.Time
}

type StatisticaLinea struct {
	NomeScheda string        `json:"nome_scheda"`
	Modalita   ModalitaLinea `json:"modalita"`
	Viva       bool          `json:"viva"`
	InPausa    bool          `json:"in_pausa"`
	PingMs     int64         `json:"ping_ms"`
	TotaleMB   uint64        `json:"totale_mb"`
}

type Smistatore struct {
	mu    sync.Mutex
	linee []*StatoLinea
}

func Nuovo(cfgs []ConfigLinea) *Smistatore {
	out := make([]*StatoLinea, 0, len(cfgs))
	for _, c := range cfgs {
		if c.Modalita == "" {
			c.Modalita = ModalitaAttiva
		}
		if c.ScadenzaBattito <= 0 {
			c.ScadenzaBattito = 2500 * time.Millisecond
		}
		if c.MaxMbps <= 0 {
			c.MaxMbps = 300
		}
		out = append(out, &StatoLinea{
			Cfg:  c,
			SRTT: 35 * time.Millisecond,
		})
	}
	return &Smistatore{linee: out}
}

func (s *Smistatore) RegistraBattito(nomeScheda string, rtt time.Duration, ora time.Time) {
	s.mu.Lock()
	defer s.mu.Unlock()
	for _, l := range s.linee {
		if l.Cfg.NomeScheda == nomeScheda {
			if !l.Viva {
				l.SRTT = rtt
			} else {
				l.SRTT = (7*l.SRTT + rtt) / 8
			}
			l.Viva = true
			l.UltimoBattito = ora
			return
		}
	}
}

func (s *Smistatore) RegistraCadutaLinea(nomeScheda string, ora time.Time) {
	s.mu.Lock()
	defer s.mu.Unlock()

	altreLineeVive := 0
	var bersaglio *StatoLinea
	for _, l := range s.linee {
		if l.Cfg.NomeScheda == nomeScheda {
			bersaglio = l
		} else if l.Viva && ora.Sub(l.UltimoBattito) <= l.Cfg.ScadenzaBattito && l.Cfg.Modalita != ModalitaSpenta {
			altreLineeVive++
		}
	}
	if bersaglio == nil {
		return
	}
	bersaglio.Viva = false
	bersaglio.ByteInVolo = 0

	if ora.Sub(bersaglio.UltimoEpisodio) < 12*time.Second {
		return
	}
	bersaglio.UltimoEpisodio = ora

	recenti := bersaglio.EpisodiCaduta[:0]
	for _, t := range bersaglio.EpisodiCaduta {
		if ora.Sub(t) <= 2*time.Minute {
			recenti = append(recenti, t)
		}
	}
	recenti = append(recenti, ora)
	bersaglio.EpisodiCaduta = recenti

	if len(recenti) >= 3 && altreLineeVive > 0 {
		bersaglio.PausaFinoA = ora.Add(60 * time.Second)
	}
}

func (s *Smistatore) ImpostaModalita(nomeScheda string, mod ModalitaLinea) {
	s.mu.Lock()
	defer s.mu.Unlock()
	for _, l := range s.linee {
		if l.Cfg.NomeScheda == nomeScheda {
			l.Cfg.Modalita = mod
			if mod == ModalitaAttiva {
				l.PausaFinoA = time.Time{}
			}
			return
		}
	}
}

func (s *Smistatore) ScegliLinea(dimensioneBlocco int, ora time.Time) (string, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	quanteAltreVive := 0
	for _, l := range s.linee {
		if l.Viva && ora.Sub(l.UltimoBattito) <= l.Cfg.ScadenzaBattito && l.Cfg.Modalita != ModalitaSpenta {
			quanteAltreVive++
		}
	}

	scegliTra := func(modRichiesta ModalitaLinea) *StatoLinea {
		var scelta *StatoLinea
		migliorArrivo := math.MaxFloat64
		for _, l := range s.linee {
			if l.Cfg.Modalita != modRichiesta {
				continue
			}
			if !l.Viva || ora.Sub(l.UltimoBattito) > l.Cfg.ScadenzaBattito {
				l.Viva = false
				continue
			}
			if ora.Before(l.PausaFinoA) && quanteAltreVive > 1 {
				continue
			}
			if l.Cfg.LimiteMB > 0 && (l.ByteTotali/(1024*1024)) >= l.Cfg.LimiteMB {
				continue
			}
			portataByteSec := (l.Cfg.MaxMbps * 1e6 / 8.0) * 0.92
			tempoCoda := float64(l.ByteInVolo+int64(dimensioneBlocco)) / portataByteSec
			arrivoStimato := l.SRTT.Seconds() + tempoCoda
			if arrivoStimato < migliorArrivo {
				migliorArrivo = arrivoStimato
				scelta = l
			}
		}
		return scelta
	}

	migliore := scegliTra(ModalitaAttiva)
	if migliore == nil {
		migliore = scegliTra(ModalitaRiserva)
	}
	if migliore == nil {
		return "", ErrNessunaLineaAttiva
	}

	migliore.ByteInVolo += int64(dimensioneBlocco)
	migliore.ByteTotali += uint64(dimensioneBlocco)
	return migliore.Cfg.NomeScheda, nil
}

func (s *Smistatore) CompletaInvio(nomeScheda string, dimensioneBlocco int) {
	s.mu.Lock()
	defer s.mu.Unlock()
	for _, l := range s.linee {
		if l.Cfg.NomeScheda == nomeScheda {
			l.ByteInVolo -= int64(dimensioneBlocco)
			if l.ByteInVolo < 0 {
				l.ByteInVolo = 0
			}
			return
		}
	}
}

func (s *Smistatore) Statistiche(ora time.Time) []StatisticaLinea {
	s.mu.Lock()
	defer s.mu.Unlock()
	out := make([]StatisticaLinea, 0, len(s.linee))
	for _, l := range s.linee {
		viva := l.Viva && ora.Sub(l.UltimoBattito) <= l.Cfg.ScadenzaBattito
		out = append(out, StatisticaLinea{
			NomeScheda: l.Cfg.NomeScheda,
			Modalita:   l.Cfg.Modalita,
			Viva:       viva,
			InPausa:    ora.Before(l.PausaFinoA),
			PingMs:     l.SRTT.Milliseconds(),
			TotaleMB:   l.ByteTotali / (1024 * 1024),
		})
	}
	return out
}
