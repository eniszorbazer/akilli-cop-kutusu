package main

import (
	"context"
	"encoding/json"
	"log"
	"math"
	"sync"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

const schema = `
CREATE TABLE IF NOT EXISTS kutular (
  id         TEXT PRIMARY KEY,
  ad         TEXT NOT NULL DEFAULT '',
  yuzde      INT,
  mesafe     REAL,
  kilit      BOOLEAN NOT NULL DEFAULT false,
  kapak      BOOLEAN NOT NULL DEFAULT false,
  esik       INT NOT NULL DEFAULT 80,
  rssi       INT,
  cevrimici  BOOLEAN NOT NULL DEFAULT false,
  son_veri   TIMESTAMPTZ,
  olusturma  TIMESTAMPTZ NOT NULL DEFAULT now()
);
CREATE TABLE IF NOT EXISTS olcumler (
  id      BIGSERIAL PRIMARY KEY,
  kutu_id TEXT NOT NULL REFERENCES kutular(id) ON DELETE CASCADE,
  zaman   TIMESTAMPTZ NOT NULL DEFAULT now(),
  yuzde   INT NOT NULL,
  mesafe  REAL,
  kilit   BOOLEAN NOT NULL DEFAULT false,
  kapak   BOOLEAN NOT NULL DEFAULT false
);
CREATE INDEX IF NOT EXISTS olcumler_kutu_zaman ON olcumler (kutu_id, zaman DESC);
CREATE TABLE IF NOT EXISTS olaylar (
  id      BIGSERIAL PRIMARY KEY,
  kutu_id TEXT NOT NULL REFERENCES kutular(id) ON DELETE CASCADE,
  zaman   TIMESTAMPTZ NOT NULL DEFAULT now(),
  olay    TEXT NOT NULL,
  detay   JSONB
);
CREATE INDEX IF NOT EXISTS olaylar_kutu_zaman ON olaylar (kutu_id, zaman DESC);
`

// Telemetri: kutu/<id>/doluluk mesajı
type Telemetry struct {
	Yuzde  int     `json:"yuzde"`
	Mesafe float64 `json:"mesafe"`
	Kilit  bool    `json:"kilit"`
	Kapak  bool    `json:"kapak"`
	Esik   int     `json:"esik"`
	RSSI   int     `json:"rssi"`
}

type Bin struct {
	ID        string     `json:"id"`
	Ad        string     `json:"ad"`
	Yuzde     *int       `json:"yuzde"`
	Mesafe    *float64   `json:"mesafe"`
	Kilit     bool       `json:"kilit"`
	Kapak     bool       `json:"kapak"`
	Esik      int        `json:"esik"`
	RSSI      *int       `json:"rssi"`
	Cevrimici bool       `json:"cevrimici"`
	SonVeri   *time.Time `json:"son_veri"`
}

type Store struct {
	db       *pgxpool.Pool
	mu       sync.Mutex
	lastSave map[string]savedPoint // her kutunun en son kaydedilen ölçümü
}

type savedPoint struct {
	at           time.Time
	yuzde        int
	kilit, kapak bool
}

func openStore(ctx context.Context, url string) (*Store, error) {
	pcfg, err := pgxpool.ParseConfig(url)
	if err != nil {
		return nil, err
	}
	// "bugün" hesabı sunucunun saat diliminden bağımsız olsun
	pcfg.ConnConfig.RuntimeParams["timezone"] = env("TZ_DB", "Europe/Istanbul")
	var db *pgxpool.Pool
	for i := 0; i < 10; i++ { // docker compose'da Postgres birkaç saniye geç açılabilir
		db, err = pgxpool.NewWithConfig(ctx, pcfg)
		if err == nil {
			if err = db.Ping(ctx); err == nil {
				break
			}
		}
		log.Printf("veritabanı bekleniyor (%v)", err)
		time.Sleep(2 * time.Second)
	}
	if err != nil {
		return nil, err
	}
	if _, err := db.Exec(ctx, schema); err != nil {
		return nil, err
	}
	return &Store{db: db, lastSave: map[string]savedPoint{}}, nil
}

func (s *Store) Close() { s.db.Close() }

func (s *Store) ensureBin(ctx context.Context, id string) error {
	_, err := s.db.Exec(ctx, `INSERT INTO kutular (id, ad) VALUES ($1, 'Kutu ' || $1) ON CONFLICT (id) DO NOTHING`, id)
	return err
}

func (s *Store) addEvent(ctx context.Context, id, olay string, detay any) {
	var raw []byte
	if detay != nil {
		raw, _ = json.Marshal(detay)
	}
	if _, err := s.db.Exec(ctx, `INSERT INTO olaylar (kutu_id, olay, detay) VALUES ($1, $2, $3)`, id, olay, raw); err != nil {
		log.Printf("olay kaydedilemedi: %v", err)
	}
}

// Telemetri gelince: kutunun son durumunu güncelle, gerekirse ölçüm satırı ekle.
func (s *Store) saveTelemetry(ctx context.Context, id string, t Telemetry) {
	if err := s.ensureBin(ctx, id); err != nil {
		log.Printf("kutu eklenemedi: %v", err)
		return
	}
	var wasOnline bool
	err := s.db.QueryRow(ctx, `
		UPDATE kutular SET yuzde=$2, mesafe=$3, kilit=$4, kapak=$5, esik=$6, rssi=$7, son_veri=now(), cevrimici=true
		WHERE id=$1 RETURNING (SELECT cevrimici FROM kutular WHERE id=$1)`,
		id, t.Yuzde, t.Mesafe, t.Kilit, t.Kapak, t.Esik, t.RSSI).Scan(&wasOnline)
	if err != nil {
		log.Printf("kutu güncellenemedi: %v", err)
		return
	}
	if !wasOnline {
		s.addEvent(ctx, id, "cevrimici", nil)
	}

	// Ölçüm tablosu: değer değiştiyse ya da son kayıttan 30 sn geçtiyse yaz
	s.mu.Lock()
	last, ok := s.lastSave[id]
	save := !ok || last.yuzde != t.Yuzde || last.kilit != t.Kilit || last.kapak != t.Kapak || time.Since(last.at) >= 30*time.Second
	if save {
		s.lastSave[id] = savedPoint{at: time.Now(), yuzde: t.Yuzde, kilit: t.Kilit, kapak: t.Kapak}
	}
	s.mu.Unlock()
	if save {
		if _, err := s.db.Exec(ctx, `INSERT INTO olcumler (kutu_id, yuzde, mesafe, kilit, kapak) VALUES ($1,$2,$3,$4,$5)`,
			id, t.Yuzde, t.Mesafe, t.Kilit, t.Kapak); err != nil {
			log.Printf("ölçüm kaydedilemedi: %v", err)
		}
	}
}

func (s *Store) setOnline(ctx context.Context, id string, online bool) {
	if err := s.ensureBin(ctx, id); err != nil {
		return
	}
	tag, err := s.db.Exec(ctx, `UPDATE kutular SET cevrimici=$2 WHERE id=$1 AND cevrimici<>$2`, id, online)
	if err == nil && tag.RowsAffected() > 0 {
		if online {
			s.addEvent(ctx, id, "cevrimici", nil)
		} else {
			s.addEvent(ctx, id, "cevrimdisi", nil)
		}
	}
}

// Belirli süredir veri gelmeyen kutuları çevrimdışı say (LWT gelmese bile).
func (s *Store) watchOffline(ctx context.Context, after time.Duration) {
	tick := time.NewTicker(5 * time.Second)
	defer tick.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-tick.C:
			rows, err := s.db.Query(ctx, `UPDATE kutular SET cevrimici=false
				WHERE cevrimici AND son_veri < now() - make_interval(secs => $1) RETURNING id`, after.Seconds())
			if err != nil {
				continue
			}
			ids, _ := pgx.CollectRows(rows, pgx.RowTo[string])
			for _, id := range ids {
				s.addEvent(ctx, id, "cevrimdisi", map[string]string{"neden": "veri gelmiyor"})
			}
		}
	}
}

const binCols = `id, ad, yuzde, mesafe, kilit, kapak, esik, rssi, cevrimici, son_veri`

func scanBin(row pgx.Row) (Bin, error) {
	var b Bin
	var mesafe *float32
	err := row.Scan(&b.ID, &b.Ad, &b.Yuzde, &mesafe, &b.Kilit, &b.Kapak, &b.Esik, &b.RSSI, &b.Cevrimici, &b.SonVeri)
	if mesafe != nil {
		m := math.Round(float64(*mesafe)*10) / 10
		b.Mesafe = &m
	}
	return b, err
}

func (s *Store) listBins(ctx context.Context) ([]Bin, error) {
	rows, err := s.db.Query(ctx, `SELECT `+binCols+` FROM kutular ORDER BY id`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []Bin{}
	for rows.Next() {
		b, err := scanBin(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, b)
	}
	return out, rows.Err()
}

func (s *Store) getBin(ctx context.Context, id string) (Bin, error) {
	return scanBin(s.db.QueryRow(ctx, `SELECT `+binCols+` FROM kutular WHERE id=$1`, id))
}

type Point struct {
	Zaman time.Time `json:"zaman"`
	Yuzde int       `json:"yuzde"`
}

// Geçmiş: istenen saat aralığını en fazla ~96 noktaya indirger (her dilimde en yüksek doluluk).
func (s *Store) history(ctx context.Context, id string, hours int) ([]Point, error) {
	bucket := math.Max(60, float64(hours)*3600/96)
	rows, err := s.db.Query(ctx, `
		SELECT to_timestamp(floor(extract(epoch FROM zaman) / $3) * $3) AS t, max(yuzde)
		FROM olcumler WHERE kutu_id=$1 AND zaman > now() - make_interval(hours => $2)
		GROUP BY t ORDER BY t`, id, hours, bucket)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, func(r pgx.CollectableRow) (Point, error) {
		var p Point
		err := r.Scan(&p.Zaman, &p.Yuzde)
		return p, err
	})
}

type Event struct {
	Zaman time.Time       `json:"zaman"`
	Olay  string          `json:"olay"`
	Detay json.RawMessage `json:"detay,omitempty"`
}

func (s *Store) events(ctx context.Context, id string, limit int) ([]Event, error) {
	rows, err := s.db.Query(ctx, `SELECT zaman, olay, detay FROM olaylar WHERE kutu_id=$1 ORDER BY zaman DESC LIMIT $2`, id, limit)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, func(r pgx.CollectableRow) (Event, error) {
		var e Event
		var raw []byte
		err := r.Scan(&e.Zaman, &e.Olay, &raw)
		if len(raw) > 0 {
			e.Detay = raw
		}
		return e, err
	})
}

type DayCount struct {
	Gun    string `json:"gun"`
	Acilma int    `json:"acilma"`
}

// Son N günün kapak açılma sayıları (yerel saate göre gün).
func (s *Store) dailyOpens(ctx context.Context, id string, days int) ([]DayCount, error) {
	rows, err := s.db.Query(ctx, `
		SELECT to_char(g.gun, 'YYYY-MM-DD'), count(o.id)
		FROM generate_series(current_date - ($2::int - 1), current_date, interval '1 day') AS g(gun)
		LEFT JOIN olaylar o ON o.kutu_id=$1 AND o.olay='kapak_acildi' AND o.zaman::date = g.gun::date
		GROUP BY g.gun ORDER BY g.gun`, id, days)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, func(r pgx.CollectableRow) (DayCount, error) {
		var d DayCount
		err := r.Scan(&d.Gun, &d.Acilma)
		return d, err
	})
}

// Dolma tahmini: son boşaltmadan bu yana ölçümlere doğru uydurur, eşiğe kaç saat kaldığını verir.
func (s *Store) fillEstimate(ctx context.Context, id string, current, threshold int) (*float64, *float64) {
	rows, err := s.db.Query(ctx, `SELECT zaman, yuzde FROM olcumler WHERE kutu_id=$1 AND zaman > now() - interval '24 hours' ORDER BY zaman`, id)
	if err != nil {
		return nil, nil
	}
	pts, err := pgx.CollectRows(rows, func(r pgx.CollectableRow) (Point, error) {
		var p Point
		err := r.Scan(&p.Zaman, &p.Yuzde)
		return p, err
	})
	if err != nil || len(pts) < 3 {
		return nil, nil
	}
	// son boşaltma: zirveden 15 puandan fazla düşüş
	start, peak := 0, pts[0].Yuzde
	for i, p := range pts {
		if p.Yuzde > peak {
			peak = p.Yuzde
		}
		if peak-p.Yuzde >= 15 {
			start, peak = i, p.Yuzde
		}
	}
	seg := pts[start:]
	if len(seg) < 3 || seg[len(seg)-1].Zaman.Sub(seg[0].Zaman) < 2*time.Minute {
		return nil, nil
	}
	t0 := seg[0].Zaman
	var n, sx, sy, sxx, sxy float64
	for _, p := range seg {
		x := p.Zaman.Sub(t0).Hours()
		y := float64(p.Yuzde)
		n++
		sx += x
		sy += y
		sxx += x * x
		sxy += x * y
	}
	den := n*sxx - sx*sx
	if den == 0 {
		return nil, nil
	}
	slope := (n*sxy - sx*sy) / den // yüzde / saat
	rate := math.Round(slope*10) / 10
	if slope < 0.2 {
		return nil, &rate
	}
	h := float64(threshold-current) / slope
	if h < 0 {
		h = 0
	}
	h = math.Round(h*10) / 10
	return &h, &rate
}
