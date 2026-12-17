package main

import (
	"flag"
	"fmt"
	"log"
	"os"
	"time"

	"github.com/cristalhq/aconfig"
	"github.com/cristalhq/aconfig/aconfigtoml"
	_ "github.com/go-sql-driver/mysql"
	"github.com/jmoiron/sqlx"
	"github.com/prgra/qgen/config"
	"github.com/prgra/qgen/gen"
	"github.com/prgra/qgen/vase"
)

type Report struct {
	G       gen.Generator
	ErrCode int
}

// stamper задаёт общий временной маркер для имён файлов выгрузки.
type stamper interface {
	SetStamp(string)
}

func main() {
	mode := flag.String("mode", "full", "режим выгрузки: full (полная), incremental (изменившиеся), binds (только binds.txt)")
	flag.Parse()

	var cfg config.Config
	loader := aconfig.LoaderFor(&cfg, aconfig.Config{
		SkipFlags: true,
		EnvPrefix: "VASE",
		Files:     []string{"/etc/qgen.toml", "qgen.toml"},
		FileDecoders: map[string]aconfig.FileDecoder{
			".toml": aconfigtoml.New(),
		},
	})
	log.SetOutput(os.Stdout)
	if err := loader.Load(); err != nil {
		panic(err)
	}
	cfg.CalcInitDate()

	db, err := sqlx.Connect("mysql", cfg.MySQL)
	if err != nil {
		log.Println("mysql", err)
		os.Exit(1)
	}
	if cfg.MyNames != "" {
		_, err = db.Exec(fmt.Sprintf("SET NAMES %s", cfg.MyNames))
		if err != nil {
			log.Println(err)
			os.Exit(2)
		}
	}

	var reports []Report
	switch *mode {
	case "full", "incremental":
		reports = []Report{
			{&vase.AbonIdent{}, 1},
			{&vase.EndUsers{}, 7},
			{&vase.Payments{}, 2},
			{&vase.IPNets{}, 3},
			{&vase.ServiceList{}, 5},
			{&vase.Services{}, 6},
		}
	case "binds":
		reports = []Report{
			{&vase.Binds{}, 4},
		}
	default:
		log.Printf("unknown mode %q", *mode)
		os.Exit(1)
	}

	// общий временной маркер для всех файлов одного запуска
	stamp := time.Now().UTC().Format("02012006150405")
	for _, r := range reports {
		if s, ok := r.G.(stamper); ok {
			s.SetStamp(stamp)
		}
	}

	// время последнего успешного запуска vase, от него берутся изменения
	var lastRun time.Time
	dberr := db.Get(&lastRun, "SELECT date FROM qgenlog WHERE comment LIKE 'vase %' ORDER BY id DESC LIMIT 1")
	if dberr != nil {
		fmt.Println("get last date", dberr)
	}
	switch *mode {
	case "incremental":
		if !lastRun.IsZero() {
			cfg.InitDate = lastRun
		} else {
			// нет истории запусков - берём последний час
			cfg.InitDate = time.Now().Add(-time.Hour)
		}
		cfg.PaySince = cfg.InitDate
	case "full":
		// объектные отчёты выгружаются с cfg.InitDate (по умолчанию 2000-01-01),
		// платежи - потоковый отчёт, только новые события с прошлого запуска
		cfg.PaySince = lastRun
	}

	t := time.Now()
	for _, r := range reports {
		var localPath string
		localPath, err = gen.WriteToFile(r.G, cfg, db)
		if err != nil {
			log.Printf("report %s :%v\n", r.G.GetRemoteDir()+r.G.GetFileName(), err)
			os.Exit(r.ErrCode)
		}
		err = gen.UploadFileToFTP(localPath, r.G.GetRemoteDir(), cfg)
		if err != nil {
			log.Printf("report %s :%v\n", r.G.GetRemoteDir()+r.G.GetFileName(), err)
			os.Exit(r.ErrCode)
		}
	}
	_, err = db.Exec("INSERT INTO qgenlog (date, comment) values(?,?)", t, "vase "+*mode)
	if err != nil {
		fmt.Println("can't insert into log", err)
	}
}
