package vase

import (
	"time"

	"github.com/prgra/qgen/config"
)

const dateTimeLayout = "2006-01-02 15:04:05"

// base хранит временной маркер выгрузки. Он одинаков для всех файлов одного
// запуска, чтобы набор выгрузок был консистентным (требование VAS Experts).
type base struct {
	stamp string
}

// SetStamp задаёт временной маркер для имени файла (формат DDmmYYYYHHMMSS).
func (b *base) SetStamp(s string) {
	b.stamp = s
}

// fileStamp возвращает маркер выгрузки, а если он не задан - текущее время UTC.
func (b *base) fileStamp() string {
	if b.stamp != "" {
		return b.stamp
	}
	return time.Now().UTC().Format("02012006150405")
}

// objectSince возвращает границу выборки изменившихся объектов по cfg.InitDate.
func objectSince(cfg config.Config) string {
	t := cfg.InitDate
	if t.IsZero() {
		t = time.Date(2000, 1, 1, 0, 0, 0, 0, time.UTC)
	}
	return t.Format(dateTimeLayout)
}

// paymentsSince возвращает границу выборки новых платежей (потоковая выгрузка).
func paymentsSince(cfg config.Config) string {
	if !cfg.PaySince.IsZero() {
		return cfg.PaySince.Format(dateTimeLayout)
	}
	return objectSince(cfg)
}
