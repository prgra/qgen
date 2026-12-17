package gen

import (
	"fmt"
	"io"
	"log"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"github.com/jlaffaye/ftp"
	"github.com/jmoiron/sqlx"
	"github.com/prgra/qgen/config"
	"golang.org/x/text/encoding/charmap"
)

// UploadFileToFTP загружает локальный файл на FTP в каталог remoteDir.
func UploadFileToFTP(localPath, remoteDir string, cfg config.Config) error {
	if cfg.FTPHost == "" {
		return fmt.Errorf("ftp host is not configured")
	}
	f, err := os.Open(localPath)
	if err != nil {
		return fmt.Errorf("open %s: %w", localPath, err)
	}
	defer f.Close()

	c, err := ftp.Dial(cfg.FTPHost, ftp.DialWithTimeout(5*time.Second))
	if err != nil {
		return err
	}
	defer c.Quit()

	err = c.Login(cfg.FTPUser, cfg.FTPPass)
	if err != nil {
		return err
	}

	remote := filepath.Base(localPath)
	if remoteDir != "" {
		if err := ensureRemoteDir(c, remoteDir); err != nil {
			return fmt.Errorf("remote dir %s: %w", remoteDir, err)
		}
	}
	log.Println("uploading", strings.TrimRight(remoteDir, "/")+"/"+remote)
	err = c.Stor(remote, f)
	if err != nil {
		return fmt.Errorf("upload %s: %w", remote, err)
	}
	return nil
}

// ensureRemoteDir переходит в каталог dir на FTP, создавая недостающие каталоги.
func ensureRemoteDir(c *ftp.ServerConn, dir string) error {
	for _, part := range strings.Split(strings.Trim(dir, "/"), "/") {
		if part == "" {
			continue
		}
		// каталог может уже существовать, тогда MakeDir вернёт ошибку
		_ = c.MakeDir(part)
		if err := c.ChangeDir(part); err != nil {
			return err
		}
	}
	return nil
}

func UploadToFTP(g Generator, cfg config.Config, db *sqlx.DB) error {
	r, err := g.Render(db, cfg)
	if err != nil {
		return err
	}
	c, err := ftp.Dial(cfg.FTPHost, ftp.DialWithTimeout(5*time.Second))
	if err != nil {
		return err
	}

	err = c.Login(cfg.FTPUser, cfg.FTPPass)
	if err != nil {
		return err
	}
	defer c.Quit()
	log.Println("uploading", g.GetRemoteDir()+"/"+g.GetFileName())
	reader, writer := io.Pipe()
	defer reader.Close()
	var wg sync.WaitGroup
	wg.Add(1)
	go func(wg *sync.WaitGroup) {
		err = c.Stor(g.GetRemoteDir()+"/"+g.GetFileName(), reader)
		if err != nil {
			log.Println("upload", err)
		}
		wg.Done()
	}(&wg)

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
		if writer != nil {
			n, err2 := writer.Write([]byte(s + "\n"))
			if err2 != nil {
				return err2
			}
			if n != len(s)+1 {
				return fmt.Errorf("short write")
			}
		}
	}

	writer.Close()
	wg.Wait()
	fmt.Printf("done %d records\n", len(r))
	return nil
}
