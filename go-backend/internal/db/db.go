package db

import (
	"database/sql"
	"fmt"
	"os"
	"path/filepath"

	_ "modernc.org/sqlite"
)

func Open(dbPath string) (*sql.DB, error) {
	if err := os.MkdirAll(filepath.Dir(dbPath), 0o755); err != nil {
		return nil, fmt.Errorf("create db dir: %w", err)
	}

	dsn := dbPath + "?_pragma=busy_timeout(5000)&_pragma=foreign_keys(1)&_pragma=journal_mode(WAL)"
	conn, err := sql.Open("sqlite", dsn)
	if err != nil {
		return nil, fmt.Errorf("open sqlite: %w", err)
	}
	conn.SetMaxOpenConns(1)

	if err := conn.Ping(); err != nil {
		conn.Close()
		return nil, fmt.Errorf("ping sqlite: %w", err)
	}

	if err := migrate(conn); err != nil {
		conn.Close()
		return nil, fmt.Errorf("migrate: %w", err)
	}

	if err := seed(conn); err != nil {
		conn.Close()
		return nil, fmt.Errorf("seed: %w", err)
	}

	return conn, nil
}

func migrate(conn *sql.DB) error {
	schema := `
CREATE TABLE IF NOT EXISTS users (
	id INTEGER PRIMARY KEY AUTOINCREMENT,
	name TEXT NOT NULL,
	email TEXT NOT NULL UNIQUE,
	password TEXT NOT NULL,
	phone TEXT,
	role TEXT NOT NULL DEFAULT 'jamaah',
	created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
	updated_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
);

CREATE TABLE IF NOT EXISTS paket_umrahs (
	id INTEGER PRIMARY KEY AUTOINCREMENT,
	nama TEXT NOT NULL,
	tipe TEXT NOT NULL DEFAULT 'reguler',
	deskripsi TEXT,
	harga REAL NOT NULL DEFAULT 0,
	durasi INTEGER NOT NULL DEFAULT 9,
	hotel TEXT,
	maskapai TEXT,
	tanggal_berangkat TEXT,
	lokasi_keberangkatan TEXT DEFAULT 'Jakarta',
	fasilitas TEXT,
	itinerary TEXT,
	image TEXT,
	status TEXT NOT NULL DEFAULT 'aktif',
	created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
	updated_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
);

CREATE TABLE IF NOT EXISTS jamaahs (
	id INTEGER PRIMARY KEY AUTOINCREMENT,
	user_id INTEGER UNIQUE,
	nama TEXT NOT NULL,
	email TEXT,
	telepon TEXT,
	nik TEXT,
	tempat_lahir TEXT,
	tanggal_lahir TEXT,
	jenis_kelamin TEXT CHECK(jenis_kelamin IN ('laki-laki', 'perempuan') OR jenis_kelamin IS NULL),
	pasport TEXT,
	tanggal_paspor TEXT,
	alamat TEXT,
	foto_ktp TEXT,
	foto_paspor TEXT,
	foto TEXT,
	status_verifikasi TEXT NOT NULL DEFAULT 'belum' CHECK(status_verifikasi IN ('belum', 'terverifikasi', 'ditolak')),
	created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
	updated_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
	FOREIGN KEY (user_id) REFERENCES users(id) ON DELETE CASCADE
);

CREATE TABLE IF NOT EXISTS pendaftarans (
	id INTEGER PRIMARY KEY AUTOINCREMENT,
	jamaah_id INTEGER NOT NULL,
	paket_umrah_id INTEGER NOT NULL,
	tanggal_pendaftaran TEXT NOT NULL,
	status TEXT NOT NULL DEFAULT 'pending' CHECK(status IN ('draft', 'pending', 'aktif', 'selesai', 'batal')),
	catatan TEXT,
	created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
	updated_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
	FOREIGN KEY (jamaah_id) REFERENCES jamaahs(id) ON DELETE CASCADE,
	FOREIGN KEY (paket_umrah_id) REFERENCES paket_umrahs(id) ON DELETE CASCADE
);

CREATE TABLE IF NOT EXISTS pembayarans (
	id INTEGER PRIMARY KEY AUTOINCREMENT,
	pendaftaran_id INTEGER NOT NULL,
	metode TEXT NOT NULL DEFAULT 'Transfer Bank BCA',
	jumlah REAL NOT NULL DEFAULT 0,
	biaya_admin REAL NOT NULL DEFAULT 0,
	total REAL NOT NULL DEFAULT 0,
	bukti_pembayaran TEXT,
	tanggal_bayar TEXT,
	status TEXT NOT NULL DEFAULT 'menunggu' CHECK(status IN ('menunggu', 'terverifikasi', 'ditolak')),
	created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
	updated_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
	FOREIGN KEY (pendaftaran_id) REFERENCES pendaftarans(id) ON DELETE CASCADE
);

CREATE TABLE IF NOT EXISTS sessions (
	id TEXT PRIMARY KEY,
	user_id INTEGER,
	data TEXT NOT NULL DEFAULT '{}',
	expires_at DATETIME NOT NULL,
	updated_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
);
`
	_, err := conn.Exec(schema)
	return err
}
