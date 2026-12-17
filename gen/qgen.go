package gen

import (
	"fmt"
	"os"
	"path"
	"strings"

	"github.com/jmoiron/sqlx"
	"github.com/prgra/qgen/config"
	"golang.org/x/text/encoding/charmap"
)

type Generator interface {
	Render(*sqlx.DB, config.Config) ([]string, error)
	GetFileName() string
	GetRemoteDir() string
}

func FilePath(g Generator, cfg config.Config) (string, error) {
	p, err := os.Getwd()
	if err != nil {
		return "", err
	}
	ouf := p + "/" + cfg.Path + "/" + g.GetFileName()
	if strings.HasPrefix(cfg.Path, "/") {
		ouf = cfg.Path + "/" + g.GetFileName()
	}
	return path.Clean(ouf), nil
}

// WriteToFile рендерит генератор в локальный файл и возвращает полный путь к нему.
func WriteToFile(g Generator, cfg config.Config, db *sqlx.DB) (string, error) {
	ouf, err := FilePath(g, cfg)
	if err != nil {
		return "", err
	}
	f, err := os.Create(ouf)
	if err != nil {
		return "", err
	}
	defer f.Close()

	r, err := g.Render(db, cfg)
	if err != nil {
		return "", err
	}
	for i := range r {
		// это лечит левую кодировку которую возвращает база mysql
		s := string([]rune(r[i]))
		if cfg.CSVChatset == "windows-1251" {
			enc := charmap.Windows1251.NewEncoder()
			s, err = enc.String(s)
			if err != nil {
				fmt.Println("encode", err, r[i])
			}
		}
		n, err2 := f.WriteString(s + "\n")
		if err2 != nil {
			return "", err2
		}
		if n != len(s)+1 {
			return "", fmt.Errorf("short write")
		}
	}
	if err != nil {
		return "", err
	}
	return ouf, nil
}
