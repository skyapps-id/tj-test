# RFC: Backend Sistem Manajemen Armada

- **Status:** Draft
- **Tanggal:** 2026-11-26
- **Sumber kebutuhan:** *Tes Teknis: Backend Engineer Transjakarta – Sistem Manajemen Armada* (PDF)

## 1. Ringkasan

RFC ini mengusulkan layanan backend Go yang menerima lokasi kendaraan lewat MQTT, menyimpannya ke PostgreSQL, menyajikan lokasi terakhir dan riwayat lewat REST API, serta mengirim event ke RabbitMQ saat kendaraan masuk radius geofence (default 50 m). Titik geofence dikelola lewat REST API dan di-cache di memori, sehingga pengecekan geofence di setiap pesan MQTT tidak perlu query ke database. Seluruh sistem berjalan dengan satu perintah `docker compose up`.

## 2. Latar belakang dan masalah

Operator armada perlu tahu posisi setiap bus secara near real-time beserta jejak perjalanannya. Perangkat GPS di kendaraan mengirim koordinat berkala, tetapi belum ada layanan yang menampung, menyimpan, dan mengubah data itu menjadi informasi yang bisa ditindaklanjuti.

Masalah yang diselesaikan:

- Ingest data lokasi dari banyak kendaraan dengan protokol ringan (MQTT).
- Penyimpanan historis yang bisa di-query per kendaraan dan rentang waktu.
- Notifikasi otomatis saat kendaraan tiba di titik penting (halte, depo) tanpa polling.
- Titik penting bisa ditambah atau diubah oleh operator tanpa deploy ulang.

## 3. Tujuan dan non-tujuan

**Tujuan**

1. Subscriber MQTT pada topik `/fleet/vehicle/{vehicle_id}/location` dengan validasi payload.
2. Penyimpanan ke tabel PostgreSQL `vehicle_locations` (`vehicle_id`, `latitude`, `longitude`, `timestamp`).
3. REST API (Fiber): lokasi terakhir dan riwayat berdasarkan rentang waktu.
4. REST API CRUD geofence, disimpan di tabel `geofences` dan di-cache di memori.
5. Event `geofence_entry` ke RabbitMQ (exchange `fleet.events`, queue `geofence_alerts`) saat kendaraan masuk radius geofence, plus worker yang mengonsumsinya.
6. Docker Compose berisi backend Go, PostgreSQL, RabbitMQ, Mosquitto; Dockerfile untuk aplikasi Go.
7. Bus emulator (Go) yang mensimulasikan bus dan mengirim lokasi ke MQTT setiap 2 detik.
8. README, Postman Collection, dan video demo 5–10 menit.

**Non-tujuan**

- Autentikasi/otorisasi API dan TLS untuk MQTT.
- UI peta atau dashboard.
- Geofence berbentuk poligon (hanya lingkaran: titik + radius).
- Sinkronisasi cache antar banyak instance `app` (cukup satu instance).
- Skala produksi (sharding, HA cluster).

## 4. Usulan desain

### 4.1 Arsitektur

```mermaid
flowchart LR
    P["Bus Emulator<br/>Go, tiap 2 detik"] -->|"MQTT publish<br/>/fleet/vehicle/#123;id#125;/location"| M[("Mosquitto")]
    M -->|"subscribe<br/>/fleet/vehicle/+/location"| S["Backend Go<br/>MQTT Subscriber"]
    S -->|"INSERT"| DB[("PostgreSQL<br/>vehicle_locations<br/>geofences")]
    S -->|"cek jarak"| G{"Geofence<br/>Checker"}
    G -->|"baca, tanpa query DB"| GC["Geofence Cache<br/>in-memory"]
    G -->|"publish geofence_entry"| X[["RabbitMQ<br/>exchange fleet.events"]]
    X -->|"binding"| Q[("queue<br/>geofence_alerts")]
    Q --> W["Geofence Worker<br/>Go consumer"]
    C["Client / Postman"] -->|"GET /vehicles/...<br/>CRUD /geofences"| A["REST API<br/>Fiber"]
    A -->|"SELECT / INSERT / UPDATE / DELETE"| DB
    A -->|"update setelah DB sukses"| GC
    DB -.->|"load saat start + refresh berkala"| GC
```

Alur data:

1. Saat `app` start, semua geofence dimuat dari tabel `geofences` ke cache memori.
2. Bus emulator mengirim JSON lokasi ke Mosquitto.
3. Subscriber (wildcard `+`) menerima pesan, memvalidasi, lalu menyimpan ke PostgreSQL.
4. Geofence checker menghitung jarak ke setiap geofence **dari cache**; jika kendaraan baru masuk radius, event dipublikasikan ke RabbitMQ.
5. Worker mengonsumsi `geofence_alerts` dan mencatat (log) event; bisa diperluas ke notifikasi.
6. REST API membaca data lokasi dari PostgreSQL. Perubahan geofence lewat API ditulis ke DB dulu, lalu cache diperbarui.

### 4.2 Struktur proyek

```
.
├── cmd/
│   ├── server/        # MQTT subscriber + REST API + geofence publisher
│   ├── worker/        # consumer geofence_alerts
│   └── bus-emulator/  # simulasi bus, publish lokasi ke MQTT
├── internal/
│   ├── config/            # load env config
│   ├── entity/            # struct Location, Geofence, GeofenceEvent
│   ├── handler/           # lapisan delivery: terima input, validasi, panggil usecase
│   │   ├── http/          # handler Fiber: vehicles, geofences, health
│   │   ├── mqtt/          # subscriber /fleet/vehicle/+/location
│   │   └── amqp/          # consumer geofence_alerts (dipakai worker)
│   ├── usecase/           # logika bisnis, hanya bergantung pada interface
│   │   ├── location.go    # simpan lokasi, ambil lokasi terakhir & riwayat
│   │   └── geofence.go    # CRUD geofence, haversine, deteksi entry, publish event
│   └── repository/        # akses data & sistem eksternal
│       ├── location_postgres.go   # tabel vehicle_locations
│       ├── geofence_postgres.go   # tabel geofences
│       ├── geofence_cache.go      # decorator in-memory di atas geofence_postgres
│       └── event_rabbitmq.go      # publish ke exchange fleet.events
├── migrations/            # 001_create_vehicle_locations.sql, 002_create_geofences.sql
├── Dockerfile
├── docker-compose.yml
├── postman_collection.json
└── README.md
```

Arah dependensi: `handler → usecase → repository`. Usecase mendefinisikan interface (`LocationRepository`, `GeofenceRepository`, `EventPublisher`) yang diimplementasikan repository, sehingga usecase bisa di-unit test dengan mock. Wiring semua lapisan dilakukan di `cmd/*/main.go`.

Cache dipasang sebagai **decorator**: `geofence_cache.go` mengimplementasikan `GeofenceRepository` yang sama dan membungkus `geofence_postgres.go`. Usecase tidak tahu ada cache, dan cache bisa dilepas tanpa mengubah usecase.

Satu Dockerfile multi-stage menghasilkan tiga binary; service di Compose memilih binary lewat `command`.

### 4.3 Ingest MQTT dan validasi

- Topik: `/fleet/vehicle/{vehicle_id}/location`, subscribe dengan `/fleet/vehicle/+/location`, QoS 1.
- Library: `github.com/eclipse/paho.mqtt.golang`.
- Payload:

```json
{
  "vehicle_id": "B1234XYZ",
  "latitude": -6.2088,
  "longitude": 106.8456,
  "timestamp": 1715003456
}
```

Aturan validasi (pesan yang gagal di-log lalu dibuang, tidak menghentikan subscriber):

| Field | Aturan |
| --- | --- |
| `vehicle_id` | wajib, string tidak kosong, sama dengan `{vehicle_id}` di topik |
| `latitude` | wajib, angka, -90 s.d. 90 |
| `longitude` | wajib, angka, -180 s.d. 180 |
| `timestamp` | wajib, integer Unix detik, > 0 |
| JSON | harus valid; field tak dikenal ditolak (`DisallowUnknownFields`) |

Catatan: karena nilai `0` valid untuk koordinat, field dipetakan ke pointer (`*float64`) agar "tidak ada" bisa dibedakan dari `0`.

### 4.4 Penyimpanan PostgreSQL

PDF menulis nama tabel `vehicle_loctions` (kemungkinan typo). Usulan: pakai `vehicle_locations` (lihat Pertanyaan Terbuka).

```sql
-- 001_create_vehicle_locations.sql
CREATE TABLE IF NOT EXISTS vehicle_locations (
    id          BIGSERIAL PRIMARY KEY,
    vehicle_id  VARCHAR(32)      NOT NULL,
    latitude    DOUBLE PRECISION NOT NULL,
    longitude   DOUBLE PRECISION NOT NULL,
    timestamp   BIGINT           NOT NULL
);

CREATE INDEX IF NOT EXISTS idx_vehicle_locations_vehicle_ts
    ON vehicle_locations (vehicle_id, timestamp DESC);

-- 002_create_geofences.sql
CREATE TABLE IF NOT EXISTS geofences (
    id             BIGSERIAL PRIMARY KEY,
    name           VARCHAR(100)     NOT NULL,
    latitude       DOUBLE PRECISION NOT NULL,
    longitude      DOUBLE PRECISION NOT NULL,
    radius_meters  DOUBLE PRECISION NOT NULL DEFAULT 50 CHECK (radius_meters > 0),
    created_at     TIMESTAMPTZ      NOT NULL DEFAULT now(),
    updated_at     TIMESTAMPTZ      NOT NULL DEFAULT now()
);

-- seed agar demo langsung jalan tanpa input manual
INSERT INTO geofences (name, latitude, longitude, radius_meters)
VALUES ('Bundaran HI', -6.2088, 106.8456, 50);
```

- `timestamp` lokasi disimpan sebagai `BIGINT` (Unix detik) agar sama persis dengan payload dan parameter API.
- Index komposit `(vehicle_id, timestamp DESC)` melayani kedua query API lokasi.
- Tabel `geofences` tidak butuh index tambahan karena dibaca sekaligus ke cache, bukan per pesan.
- Driver: `github.com/jackc/pgx/v5` dengan connection pool; migrasi dijalankan saat start (file SQL di `migrations/`, di-mount ke `docker-entrypoint-initdb.d` atau via `golang-migrate`).

### 4.5 REST API (Fiber)

| Method | Endpoint | Keterangan |
| --- | --- | --- |
| GET | `/vehicles/{vehicle_id}/location` | Lokasi terakhir |
| GET | `/vehicles/{vehicle_id}/history?start=&end=` | Riwayat dalam rentang waktu (Unix detik, inklusif) |
| POST | `/geofences` | Buat geofence |
| GET | `/geofences` | Daftar geofence |
| GET | `/geofences/{id}` | Detail geofence |
| PUT | `/geofences/{id}` | Ubah geofence |
| DELETE | `/geofences/{id}` | Hapus geofence |
| GET | `/health` | Health check untuk Compose |

#### Lokasi kendaraan

Lokasi terakhir:

```sql
SELECT vehicle_id, latitude, longitude, timestamp
FROM vehicle_locations
WHERE vehicle_id = $1
ORDER BY timestamp DESC
LIMIT 1;
```

Respons `200`:

```json
{ "vehicle_id": "B1234XYZ", "latitude": -6.2088, "longitude": 106.8456, "timestamp": 1715003456 }
```

Riwayat:

```sql
SELECT vehicle_id, latitude, longitude, timestamp
FROM vehicle_locations
WHERE vehicle_id = $1 AND timestamp BETWEEN $2 AND $3
ORDER BY timestamp ASC;
```

Respons `200`: array objek dengan bentuk yang sama; array kosong `[]` jika tidak ada data.

#### Geofence

Request `POST /geofences` dan `PUT /geofences/{id}`:

```json
{ "name": "Halte Sarinah", "latitude": -6.1875, "longitude": 106.8234, "radius_meters": 50 }
```

Respons `201` (POST) / `200` (PUT, GET):

```json
{
  "id": 2,
  "name": "Halte Sarinah",
  "latitude": -6.1875,
  "longitude": 106.8234,
  "radius_meters": 50,
  "created_at": "2026-11-26T08:00:00Z",
  "updated_at": "2026-11-26T08:00:00Z"
}
```

`DELETE` mengembalikan `204` tanpa body.

Validasi input geofence:

| Field | Aturan |
| --- | --- |
| `name` | wajib, 1–100 karakter |
| `latitude` | wajib, -90 s.d. 90 |
| `longitude` | wajib, -180 s.d. 180 |
| `radius_meters` | opsional, default 50, harus > 0 (batas atas 10.000) |

`GET /geofences` dilayani dari cache, sedangkan `GET /geofences/{id}` juga dari cache dengan fallback ke DB jika tidak ditemukan.

#### Error

| Kondisi | Status | Body |
| --- | --- | --- |
| Kendaraan belum punya data (lokasi terakhir) | 404 | `{"error": "vehicle location not found"}` |
| Geofence tidak ditemukan | 404 | `{"error": "geofence not found"}` |
| `start`/`end` hilang, bukan integer, atau `start > end` | 400 | `{"error": "..."}` |
| Body geofence tidak valid / `id` bukan angka | 400 | `{"error": "..."}` |
| Error database | 500 | `{"error": "internal server error"}` |

### 4.6 State kendaraan dan pessimistic lock

Geofence selalu dibaca dari PostgreSQL (`FindContaining`, Haversine di SQL, tanpa PostGIS) supaya semua replica melihat data yang sama. Posisi tiap kendaraan terhadap geofence disimpan di tabel `vehicle_states`:

| Kolom | Isi |
| --- | --- |
| `vehicle_id` | PK |
| `last_timestamp` | timestamp lokasi terakhir yang diproses |
| `geofence_id` | geofence tempat kendaraan berada, `NULL` jika di luar |
| `entered_at` | timestamp saat masuk ke `geofence_id`, tetap selama kendaraan di geofence yang sama |

Satu pesan lokasi diproses dalam satu transaksi. Baris kendaraan dikunci dengan `SELECT ... FOR UPDATE`, jadi replica lain yang memproses kendaraan yang sama menunggu sampai transaksi selesai.

**Kendaraan sudah punya state** (2 query):

```
BEGIN
  SELECT ... FROM vehicle_states WHERE vehicle_id = ? FOR UPDATE
  -- timestamp < last_timestamp → pesan telat, dilewati
  -- geofence_id lama != geofence terdekat → OUT lama, IN baru
  UPDATE vehicle_states SET geofence_id, entered_at, last_timestamp
COMMIT
```

**Kendaraan belum punya state** (pesan pertama, 2 query):

```
BEGIN
  SELECT ... FOR UPDATE                     → kosong
  INSERT ... ON CONFLICT DO NOTHING         → langsung berisi nilai akhir
  -- jika di dalam geofence → IN
COMMIT
```

**Dua replica melihat kendaraan baru bersamaan:**

```
Replica A                              Replica B
SELECT FOR UPDATE → kosong             SELECT FOR UPDATE → kosong
INSERT → berhasil (belum COMMIT)       INSERT → menunggu A (PK sama)
COMMIT → IN                            INSERT batal (ON CONFLICT), 0 baris
                                       SELECT FOR UPDATE → state milik A
                                       sama → tidak ada event, UPDATE
```

Hasilnya satu IN per masuk, berapa pun jumlah replica. Ini diuji di `detect_integration_test.go` dan secara end-to-end dengan 2 server yang menerima pesan yang sama (5 bus × 342 pesan: jumlah IN sama persis dengan hitungan independen).

### 4.7 Deteksi geofence dan RabbitMQ

- Jarak dihitung dengan rumus Haversine (radius bumi 6.371.000 m). Kendaraan berada di sebuah geofence jika jarak ≤ `radius_meters`.
- **Satu geofence per kendaraan.** Kendaraan tidak pernah IN di dua geofence sekaligus. Selama lokasi masih di dalam radius geofence sekarang, kendaraan tetap di geofence itu (hysteresis). Jika sudah keluar, atau belum di geofence mana pun, dipilih yang terdekat (`ORDER BY distance, id`; jika seri, id terkecil).
- **Event hanya saat masuk:** `geofence_entry` dikirim saat geofence terdekat berubah ke geofence lain (luar → A, atau A → B). Kendaraan yang diam di dalam radius tidak mengirim event berulang. Keluar (OUT) hanya di-log.

#### Geofence yang berdekatan

Contoh: halte A dan B berjarak 75 m, radius masing-masing 50 m. Kedua lingkaran tumpang tindih sepanjang 25 m (50 + 50 − 75), dan titik tengahnya (37,5 m) ada di area itu.

```
posisi dari A:  -50m      0m      25m   37.5m   50m      75m      125m
radius A:        (─────────●──────────────────)
radius B:                          (───────────────────●──────────)
                                   └─ overlap ─┘
```

Bus bergerak dari A ke B:

| Posisi dari A | Jarak ke A | Jarak ke B | Di dalam radius | Status | Event |
| --- | --- | --- | --- | --- | --- |
| -60 m | 60 | 135 | – | – | – |
| -40 m | 40 | 115 | A | A | **IN A** |
| 0 m | 0 | 75 | A | A | – |
| 30 m | 30 | 45 | A, B | A | – (masih di radius A) |
| 40 m | 40 | 35 | A, B | A | – (B lebih dekat, tapi masih di radius A) |
| 51 m | 51 | 24 | B | B | **OUT A + IN B** |
| 60 m | 60 | 15 | B | B | – |
| 130 m | 130 | 55 | – | – | OUT B |

- Bus tetap di A sampai keluar dari radius A, baru pindah ke B. Saat itu bus sudah 24 m dari B, jadi IN B tetap terkirim di dalam radius 50 m.
- OUT A dan IN B terjadi bersamaan, di pesan yang sama. Bus tidak sempat dianggap di luar.
- Setiap halte mendapat tepat satu IN.
- Jika bus diam di sekitar titik tengah dan GPS bergeser, statusnya tetap A karena bus masih di radius A. Tidak ada event bolak-balik.
- Jika bus datang dari luar semua geofence langsung ke area tumpang tindih, dipilih yang terdekat.

**Alternatif yang tidak dipakai:**

- *Selalu ambil yang terdekat* (tanpa hysteresis): perpindahan terjadi tepat di titik tengah (37,5 m). Jika GPS goyang di sekitar titik itu, IN A dan IN B muncul bolak-balik.
- *Per radius* (IN di setiap geofence yang memuat lokasi): bus bisa IN di A dan B sekaligus, sehingga display halte menjadi ambigu.

- Topologi RabbitMQ (dideklarasikan idempoten saat start oleh server dan worker):
  - Exchange `fleet.events`, tipe `topic`, durable.
  - Queue `geofence_alerts`, durable, di-bind dengan routing key `geofence.entry`.
- Pesan dipublikasikan dengan `delivery_mode=persistent`, `content_type=application/json`, dengan format persis sesuai soal:

```json
{
  "vehicle_id": "B1234XYZ",
  "event": "geofence_entry",
  "location": { "latitude": -6.2088, "longitude": 106.8456 },
  "timestamp": 1715003456
}
```

- Library: `github.com/rabbitmq/amqp091-go`.
- Worker: consumer pada `geofence_alerts` dengan manual ack; pesan valid di-log lalu `Ack`, pesan rusak di-`Nack` tanpa requeue.

### 4.8 Bus emulator

- Program Go di `cmd/bus-emulator`, mengirim ke `/fleet/vehicle/{vehicle_id}/location` setiap 2 detik (`time.Ticker`).
- Mensimulasikan satu atau beberapa kendaraan yang bergerak bertahap mendekati geofence seed (`-6.2088, 106.8456`), lalu melewatinya, sehingga event `geofence_entry` pasti muncul saat demo.
- Konfigurasi lewat env: `MQTT_BROKER`, `VEHICLE_IDS`, `PUBLISH_INTERVAL=2s`.

### 4.9 Docker dan deployment

`docker-compose.yml` berisi service:

| Service | Image | Port | Catatan |
| --- | --- | --- | --- |
| `mosquitto` | `eclipse-mosquitto:2` | 1883 | butuh `mosquitto.conf` dengan `listener 1883` dan `allow_anonymous true` |
| `postgres` | `postgres:16-alpine` | 5432 | volume data + init SQL (termasuk seed geofence) |
| `rabbitmq` | `rabbitmq:3-management` | 5672, 15672 | UI management untuk demo |
| `app` | build dari Dockerfile | 8080 | MQTT subscriber + API + cache geofence + publisher event |
| `worker` | build dari Dockerfile | – | consumer `geofence_alerts` |
| `bus-emulator` | build dari Dockerfile | – | mock data; bisa diaktifkan via profile |

- `depends_on` dengan `condition: service_healthy` + healthcheck (`pg_isready`, `rabbitmq-diagnostics ping`, dll.).
- Aplikasi tetap melakukan retry koneksi dengan backoff, karena healthcheck tidak menjamin semua kasus.
- Dockerfile multi-stage: `golang:1.22-alpine` untuk build, `alpine` atau `distroless` untuk runtime.

## 5. Alternatif yang dipertimbangkan

| Keputusan | Dipilih | Alternatif | Alasan |
| --- | --- | --- | --- |
| Framework HTTP | Fiber (`github.com/gofiber/fiber/v2`) | Gin | API mirip Express, ringan dan cepat (berbasis fasthttp); keduanya diizinkan oleh soal |
| Sumber geofence | Tabel DB + REST API | Env/config statis | Bisa diubah tanpa deploy ulang |
| Akses geofence saat cek | Cache in-memory | Query DB per pesan; Redis | Nol query di jalur panas; data kecil; satu instance; tanpa service tambahan |
| Invalidasi cache | Write-through + refresh berkala | TTL saja | Perubahan lewat API langsung berlaku; refresh menangkap perubahan di luar API |
| Perhitungan geofence | Haversine di Go | PostGIS `ST_DWithin` | Data sudah di memori; tidak menambah dependensi; akurat untuk radius puluhan meter |
| Status entry | In-memory map | Tabel/Redis | Cukup untuk satu instance; lebih sederhana |
| Tipe exchange | `topic` | `direct`, `fanout` | Memudahkan event lain (mis. `geofence.exit`) di masa depan |
| Insert DB | Per pesan | Batch insert | Volume demo kecil; batch bisa ditambahkan bila beban naik |
| Tipe kolom waktu lokasi | `BIGINT` Unix | `TIMESTAMPTZ` | Sama dengan kontrak API dan payload; tanpa konversi |

## 6. Risiko dan mitigasi

| Risiko | Dampak | Mitigasi |
| --- | --- | --- |
| Service start sebelum broker/DB siap | Container crash saat `docker compose up` | Healthcheck + `depends_on` + retry dengan backoff |
| Geofence diubah langsung di DB (bukan lewat API) | Cache basi hingga refresh berikutnya | Refresh berkala (default 5 menit); dokumentasikan bahwa perubahan harus lewat API |
| `app` dijalankan lebih dari satu instance | Cache antar instance tidak sinkron | Di luar scope; jalur lanjut: `LISTEN/NOTIFY` atau Redis pub/sub |
| Update cache dan pengecekan berjalan bersamaan | Data race | `sync.RWMutex`; checker membaca snapshot slice yang tidak dimutasi |
| Kendaraan diam di dalam geofence | Event duplikat tiap 2 detik | Deteksi transisi luar → dalam per `(vehicle_id, geofence_id)` |
| Status entry hilang saat restart | Satu event entry duplikat setelah restart | Diterima untuk scope ini; ke depan simpan state di DB/Redis |
| Payload tidak valid | Data kotor di DB | Validasi ketat; pesan buruk di-log dan dibuang |
| Pesan out-of-order | Lokasi terakhir salah | Query berdasarkan `timestamp`, bukan urutan insert |
| Koneksi RabbitMQ putus | Event hilang | Reconnect otomatis; pertimbangkan publisher confirms |
| Mosquitto 2.x menolak koneksi anonim | Subscriber tidak terhubung | `mosquitto.conf` eksplisit |

## 7. Rencana implementasi

1. Scaffold proyek, config, entity, Dockerfile, dan Compose untuk infrastruktur.
2. Migrasi tabel `vehicle_locations` dan `geofences` (+ seed) + repository PostgreSQL.
3. Subscriber MQTT + validasi + penyimpanan.
4. Bus emulator.
5. REST API lokasi (terakhir, riwayat) + health check.
6. Repository cache geofence + REST API CRUD geofence.
7. Geofence checker (baca dari cache) + publisher RabbitMQ + worker.
8. Unit test (validasi, Haversine, deteksi entry, cache write-through, handler API) dan uji end-to-end via Compose.
9. README, Postman Collection, rekam video demo.

### Rencana pengujian

| Pengujian | Cara verifikasi | Hasil yang diharapkan |
| --- | --- | --- |
| Publikasi MQTT | Jalankan bus emulator; `mosquitto_sub -t '/fleet/vehicle/+/location'` | Pesan muncul tiap 2 detik |
| Penyimpanan PostgreSQL | `SELECT * FROM vehicle_locations ORDER BY timestamp DESC LIMIT 5;` | Baris bertambah sesuai pesan |
| API lokasi terakhir | Postman `GET /vehicles/B1234XYZ/location` | Data terbaru, 200 |
| API riwayat | Postman `GET /vehicles/B1234XYZ/history?start=...&end=...` | Hanya data dalam rentang |
| API geofence | Postman `POST`, `GET`, `PUT`, `DELETE /geofences` | Status dan body sesuai 4.5 |
| Cache geofence | Aktifkan log query PostgreSQL (`log_statement=all`) saat bus emulator berjalan | Tidak ada `SELECT ... FROM geofences` per pesan MQTT |
| Geofence baru langsung berlaku | `POST /geofences` di jalur bus emulator, tanpa restart | Event `geofence_entry` muncul saat bus melewati titik baru |
| Geofence RabbitMQ | RabbitMQ UI (port 15672) + log worker | Pesan `geofence_entry` di `geofence_alerts` |
| Docker Compose | `docker compose up --build` | Semua service healthy |

## 8. Pertanyaan terbuka

- Nama tabel: PDF menulis `vehicle_loctions`. Pakai `vehicle_locations` (diasumsikan typo) atau ikuti persis?
- Apakah event dikirim setiap kali kendaraan berada di dalam radius, atau hanya saat masuk? RFC ini memilih hanya saat masuk.
- Payload event di soal tidak memuat geofence mana yang dimasuki. Tambahkan `geofence_id`/`geofence_name`, atau pertahankan format persis sesuai soal? RFC ini mempertahankan format soal.
- Apakah riwayat perlu paginasi/limit untuk rentang waktu yang panjang?
