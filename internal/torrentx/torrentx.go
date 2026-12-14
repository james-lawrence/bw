package torrentx

import (
	"errors"

	"github.com/james-lawrence/torrent"
)

// NewMultibind bind each socket to the torrent client.
func NewMultibind(binds ...torrent.Bindable) Multibind {
	return Multibind(binds)
}

// Multibind each binder to a torrent client.
type Multibind []torrent.Bindable

// Bind ...
func (t Multibind) Bind(cl torrent.Binder) error {
	for _, b := range t {
		if err := b.Bind(cl); err != nil {
			return err
		}
	}

	return nil
}

// Close each binder.
func (t Multibind) Close() (err error) {
	for _, b := range t {
		err = errors.Join(err, b.Close())
	}

	return err
}
