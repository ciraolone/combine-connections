package protocollo

import (
	"encoding/binary"
	"errors"
	"fmt"
	"io"
)

const (
	DimensioneIntestazione = 11
	MaxCaricoDati          = 16 * 1024
)

type TipoPacchetto uint8

const (
	TipoSalutoSessione TipoPacchetto = 1
	TipoApriFlusso     TipoPacchetto = 2
	TipoDatiFlusso     TipoPacchetto = 3
	TipoChiudiFlusso   TipoPacchetto = 4
	TipoConfermaFlusso TipoPacchetto = 5
	TipoRifiutaFlusso  TipoPacchetto = 6
	TipoBattitoCanale  TipoPacchetto = 7
	TipoRispostaCanale TipoPacchetto = 8
	TipoTestVelocita   TipoPacchetto = 9
)

var (
	ErrBloccoTroppoGrande = errors.New("protocollo: il blocco supera il limite di 16 KB")
	ErrTipoSconosciuto    = errors.New("protocollo: tipo di pacchetto non valido")
)

type Pacchetto struct {
	Tipo     TipoPacchetto
	FlussoID uint32
	Seq      uint32
	Dati     []byte
}

func ScriviPacchetto(w io.Writer, p Pacchetto) error {
	if len(p.Dati) > MaxCaricoDati {
		return ErrBloccoTroppoGrande
	}
	var hdr [DimensioneIntestazione]byte
	hdr[0] = uint8(p.Tipo)
	binary.BigEndian.PutUint32(hdr[1:5], p.FlussoID)
	binary.BigEndian.PutUint32(hdr[5:9], p.Seq)
	binary.BigEndian.PutUint16(hdr[9:11], uint16(len(p.Dati)))

	if _, err := w.Write(hdr[:]); err != nil {
		return err
	}
	if len(p.Dati) > 0 {
		_, err := w.Write(p.Dati)
		return err
	}
	return nil
}

func LeggiPacchetto(r io.Reader) (Pacchetto, error) {
	var hdr [DimensioneIntestazione]byte
	if _, err := io.ReadFull(r, hdr[:]); err != nil {
		return Pacchetto{}, err
	}
	t := TipoPacchetto(hdr[0])
	if t < TipoSalutoSessione || t > TipoTestVelocita {
		return Pacchetto{}, fmt.Errorf("%w: %d", ErrTipoSconosciuto, hdr[0])
	}
	flusso := binary.BigEndian.Uint32(hdr[1:5])
	seq := binary.BigEndian.Uint32(hdr[5:9])
	lun := int(binary.BigEndian.Uint16(hdr[9:11]))
	if lun > MaxCaricoDati {
		return Pacchetto{}, ErrBloccoTroppoGrande
	}

	var dati []byte
	if lun > 0 {
		dati = make([]byte, lun)
		if _, err := io.ReadFull(r, dati); err != nil {
			return Pacchetto{}, err
		}
	}
	return Pacchetto{Tipo: t, FlussoID: flusso, Seq: seq, Dati: dati}, nil
}

func CodificaUint64(v uint64) []byte {
	var b [8]byte
	binary.BigEndian.PutUint64(b[:], v)
	return b[:]
}

func DecodificaUint64(b []byte) (uint64, bool) {
	if len(b) < 8 {
		return 0, false
	}
	return binary.BigEndian.Uint64(b[:8]), true
}

type CodaRiordino struct {
	prossimoSeq uint32
	maxFinestra int
	inAttesa    map[uint32][]byte
	haFineSeq   bool
	fineSeq     uint32
}

func NuovaCodaRiordino(maxFinestra int) *CodaRiordino {
	if maxFinestra <= 0 {
		maxFinestra = 4096
	}
	return &CodaRiordino{
		maxFinestra: maxFinestra,
		inAttesa:    make(map[uint32][]byte),
	}
}

func (c *CodaRiordino) InserisciDati(seq uint32, dati []byte) (pronti [][]byte, fineRaggiunta bool, err error) {
	if seq < c.prossimoSeq {
		return nil, c.haFineSeq && c.prossimoSeq == c.fineSeq, nil
	}
	if _, esiste := c.inAttesa[seq]; !esiste && len(c.inAttesa) >= c.maxFinestra {
		return nil, false, errors.New("protocollo: finestra di riordino satura")
	}
	copia := make([]byte, len(dati))
	copy(copia, dati)
	c.inAttesa[seq] = copia

	return c.estraiPronti(), c.haFineSeq && c.prossimoSeq == c.fineSeq, nil
}

func (c *CodaRiordino) SegnaFineFlusso(seqFinale uint32) (fineImmediata bool) {
	c.haFineSeq = true
	c.fineSeq = seqFinale
	return c.prossimoSeq == c.fineSeq
}

func (c *CodaRiordino) estraiPronti() [][]byte {
	var out [][]byte
	for {
		blocco, ok := c.inAttesa[c.prossimoSeq]
		if !ok {
			break
		}
		delete(c.inAttesa, c.prossimoSeq)
		out = append(out, blocco)
		c.prossimoSeq++
	}
	return out
}
