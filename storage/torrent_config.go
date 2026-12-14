package storage

import (
	"crypto/sha256"
	"io"
	"log"
	"os"
	"path/filepath"
	"time"

	"github.com/james-lawrence/bw"
	"github.com/james-lawrence/bw/internal/envx"
	"github.com/james-lawrence/bw/internal/langx"
	"github.com/james-lawrence/torrent"
	"github.com/james-lawrence/torrent/connections"
	"github.com/james-lawrence/torrent/dht/int160"
	"github.com/james-lawrence/torrent/metainfo"
	tstorage "github.com/james-lawrence/torrent/storage"
	"github.com/pkg/errors"
)

// metadataDir the directory within the data directory caching the metadata of the torrents.
const metadataDir = ".metadata"

// TorrentOption ...
type TorrentOption func(*TorrentConfig)

// TorrentOptionBind set listener binder for the torrent.
func TorrentOptionBind(b torrent.Bindable) TorrentOption {
	return func(c *TorrentConfig) {
		c.b = b
	}
}

// TorrentOptionDataDir set the directory to store data in.
func TorrentOptionDataDir(a string) TorrentOption {
	return func(c *TorrentConfig) {
		c.dir = a
	}
}

// uploads are single file torrents stored directly within the data directory
// using the name of the file (the deployment id).
func dataPathMaker(baseDir string, _ int160.T, info *metainfo.Info, _ *metainfo.FileInfo) string {
	return filepath.Join(baseDir, info.Name)
}

// NewTorrent ...
func NewTorrent(cls cluster, options ...TorrentOption) (c TorrentConfig, err error) {
	var (
		util TorrentUtil
	)

	c = langx.Clone(TorrentConfig{
		c: cls,
	}, options...)

	logger := log.New(io.Discard, "", 0)
	debug := log.New(io.Discard, "", 0)
	if envx.Boolean(false, bw.EnvLogsVerbose) {
		logger = log.New(os.Stderr, "TORRENT ", 0)
		debug = log.New(os.Stderr, "TORRENT DEBUG ", 0)
	}

	// the metadata and piece completion caches live in sub directories, which are ignored when loading the data
	// directory. the library defaults the piece cache to the user cache directory, so pin it here to keep
	// everything the torrent subsystem reads and writes within the data directory.
	c.metadata = torrent.NewMetadataCache(filepath.Join(c.dir, metadataDir))
	c.ClientConfig = torrent.NewDefaultClientConfig(
		c.metadata,
		tstorage.NewFile(c.dir, tstorage.FileOptionPathMaker(dataPathMaker)),
		torrent.ClientConfigCacheDirectory(filepath.Join(c.dir, ".bitmaps")),
		torrent.ClientConfigInfoLogger(logger),
		torrent.ClientConfigDebugLogger(debug),
		torrent.ClientConfigSeed(true),
		// healthy keeps the library default (4s), starving is configurable.
		torrent.ClientConfigDialTimeouts(1*time.Second, envx.Duration(4*time.Second, bw.EnvTorrentDialTimeout)),
		torrent.ClientConfigFirewall(connections.NewFirewall(
			connections.BanInvalidPort{},
			// connections.NewBloomBanIP(10*time.Minute),
		)),
	)

	if c.client, err = torrent.NewGateway(c.b).BindMaybe(torrent.NewClient(c.ClientConfig)); err != nil {
		return c, errors.WithStack(err)
	}

	if err = util.loadDir(c.dir, c.client); err != nil {
		return c, errors.WithStack(err)
	}

	return c, nil
}

// TorrentConfig ...
type TorrentConfig struct {
	b        torrent.Bindable
	c        cluster
	dir      string
	metadata torrent.MetadataStore
	*torrent.ClientConfig
	client *torrent.Client
}

// Downloader ...
func (t TorrentConfig) Downloader() DownloadProtocol {
	return torrentP{
		c:      t.c,
		dir:    t.dir,
		client: t.client,
	}
}

// Uploader ...
func (t TorrentConfig) Uploader() UploadProtocol {
	return torrentP{
		c:      t.c,
		dir:    t.dir,
		client: t.client,
	}
}

type torrentP struct {
	c      cluster
	dir    string
	client *torrent.Client
	util   TorrentUtil
}

func (t torrentP) Protocol() string {
	return torrentProtocol
}

func (t torrentP) New() Downloader {
	return torrentD{
		c:      t.c,
		dir:    t.dir,
		client: t.client,
		stall:  envx.Duration(120*time.Second, bw.EnvTorrentStallTimeout),
	}
}

func (t torrentP) NewUpload(bytes uint64) (Uploader, error) {
	var (
		err error
		dst *os.File
	)

	if dst, err = t.util.createFile(t.dir); err != nil {
		return nil, errors.WithStack(err)
	}

	return torrentU{
		sha:    sha256.New(),
		dst:    dst,
		client: t.client,
	}, nil
}
