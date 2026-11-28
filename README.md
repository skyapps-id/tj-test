# Fleet Management – Transjakarta

Backend sistem manajemen armada:
- menerima lokasi kendaraan lewat MQTT dan menyimpannya di PostgreSQL
- menyediakan REST API untuk lokasi terakhir dan riwayat perjalanan
- mengirim event ke RabbitMQ saat kendaraan memasuki radius geofence (default 50 m)

Stack: Go 1.25, Fiber, GORM (PostgreSQL), Eclipse Paho (MQTT), amqp091-go (RabbitMQ).

## Quick start

Prasyarat: Docker dengan Compose v2.

```bash
cp .env.example .env
docker compose up -d --build
```

Tunggu sekitar 30 detik, lalu cek:

```bash
docker compose ps                                # status semua service
curl localhost:8080/vehicles/B1234XYZ/location   # lokasi terakhir bus dari emulator
docker compose logs -f app                       # lokasi masuk + geofence event IN/OUT
docker compose logs -f worker                    # geofence alert dari RabbitMQ
```

- Swagger UI: http://localhost:8080/swagger/index.html
- RabbitMQ UI: http://localhost:15672 (guest / guest)
- Berhenti: `docker compose down` (tambah `-v` untuk menghapus data)

Penjelasan setiap service ada di [Menjalankan](#menjalankan).

## Status terhadap soal

| Kebutuhan | Status |
| --- | --- |
| MQTT `/fleet/vehicle/{vehicle_id}/location` + validasi | ✅ |
| Simpan lokasi ke PostgreSQL | ✅ |
| `GET /vehicles/{vehicle_id}/location` | ✅ |
| `GET /vehicles/{vehicle_id}/history?start=&end=` | ✅ |
| Event geofence ke RabbitMQ (`fleet.events` → `geofence_alerts`) | ✅ |
| Worker consumer `geofence_alerts` | ✅ |
| Mock publisher (bus emulator) tiap 2 detik | ✅ |
| Docker Compose: backend, worker, bus emulator, PostgreSQL, Mosquitto, RabbitMQ + Dockerfile | ✅ |
| Postman collection | ✅ [Fleet Management API.postman_collection.json](Fleet%20Management%20API.postman_collection.json) |
| Tambahan: CRUD geofence lewat API, Swagger UI | ✅ |

## Arsitektur

```
bus emulator ──MQTT──▶ Mosquitto ──▶ server (cmd/rest) ──▶ PostgreSQL
                                        │  ▲
                                        │  └── REST API (Fiber)
                                        ▼
                         RabbitMQ  fleet.events ──geofence.entry──▶ geofence_alerts ──▶ worker (cmd/worker)
```

| Program | Fungsi |
| --- | --- |
| `cmd/rest` | REST API dan subscriber MQTT dalam satu proses. Menyimpan lokasi, mendeteksi geofence, dan publish event ke RabbitMQ. |
| `cmd/worker` | Consumer queue `geofence_alerts`. Memvalidasi setiap alert lalu menulisnya ke log. |
| `cmd/bus_emulator` | Mock publisher yang mengirim lokasi bus ke MQTT. |
| `cmd/migrate` | Migrasi database (`up` / `down`). |

Struktur kode mengikuti lapisan `handler → usecase → repository`, dengan interface di `internal/ports`:

```
cmd/                      entry point
internal/
  handler/                HTTP (Fiber), MQTT, dan AMQP: parsing + validasi
  usecase/                logika bisnis (lokasi, geofence, deteksi entry)
  repository/             akses PostgreSQL (GORM)
  publisher/              publish event ke RabbitMQ
  ports/                  interface repository, usecase, publisher
  entity/                 struct domain
  router/                 pemetaan route HTTP, topic MQTT, dan queue AMQP
  driver/                 koneksi PostgreSQL dan topologi RabbitMQ
  migration/              migrasi skema + seed geofence
  pkg/                    logger, mqtt, rabbitmq, validator, geo, response, apperror
docs/                     Swagger (dibuat dengan `make swag`)
deploy/mosquitto/         konfigurasi Mosquitto
```

## Menjalankan

### Docker Compose

Perintahnya ada di [Quick start](#quick-start). `docker compose up` menjalankan service berikut secara berurutan:

| Service | Fungsi |
| --- | --- |
| `postgres`, `mosquitto`, `rabbitmq` | infrastruktur, ditunggu sampai sehat |
| `migrate` | membuat tabel dan seed geofence, lalu berhenti |
| `app` | server: REST API di http://localhost:8080 dan subscriber MQTT |
| `worker` | consumer `geofence_alerts` |
| `bus-emulator` | mengirim lokasi bus (`VEHICLE_IDS`) setiap `PUBLISH_INTERVAL`, mulai setelah `app` sehat |

- Service aplikasi membaca konfigurasi dari `.env`, misalnya `LOG_LEVEL`, `VEHICLE_IDS`, dan `RABBITMQ_CONCURRENCY`. Host database, MQTT, dan RabbitMQ otomatis diarahkan ke service compose, jadi nilai `localhost` di `.env` tidak perlu diubah. Kalau `.env` tidak ada, nilai default yang dipakai.
- Image `fleet-management` berisi keempat program (`server`, `worker`, `bus-emulator`, `migrate`). Setiap service hanya menjalankan command yang berbeda.
- Bus emulator bergerak bolak-balik sejauh ±200 m melewati geofence seed `(-6.2088, 106.8456)`, 30 m per pesan. Event masuk pertama muncul sekitar 15 detik setelah emulator mulai, lalu berulang kira-kira setiap 30 detik.

### Tanpa Docker untuk aplikasinya (development)

Prasyarat: Go 1.25+ dan Docker untuk infrastrukturnya.

```bash
cp .env.example .env
docker compose up -d postgres mosquitto rabbitmq
make migrate-up
```

Lalu jalankan masing-masing program di terminal terpisah:

```bash
make dev        # server di :8080
make worker     # consumer geofence_alerts
make emulator   # bus emulator
```

Jangan menjalankan `make dev` bersamaan dengan service `app` di compose. Keduanya memakai port 8080 dan MQTT client ID yang sama.

### Perintah Make

| Perintah | Fungsi |
| --- | --- |
| `make dev` / `make run` | jalankan server (`run` build dulu ke `bin/`) |
| `make worker` | jalankan worker |
| `make emulator` | jalankan bus emulator |
| `make migrate-up` / `make migrate-down` | migrasi database |
| `make test` | unit test |
| `make swag` | buat ulang dokumentasi Swagger |

## Konfigurasi

Semua konfigurasi lewat environment variable atau file `.env`. Daftar lengkap ada di [.env.example](.env.example).

| Variabel | Default | Keterangan |
| --- | --- | --- |
| `SERVER_PORT` | `8080` | port REST API |
| `LOG_LEVEL` | `info` | `debug` menambahkan file:line di log |
| `ENABLE_SWAGGER` | `true` | Swagger UI di `/swagger/index.html` |
| `DB_HOST`, `DB_PORT`, `DB_USER`, `DB_PASSWORD`, `DB_NAME` | `localhost`, `5432`, `postgres`, `postgres`, `fleet` | PostgreSQL |
| `MQTT_BROKER` | `tcp://localhost:1883` | |
| `MQTT_CLIENT_ID` | `fleet-server` | harus unik per proses yang terhubung |
| `MQTT_LOCATION_TOPIC` | `/fleet/vehicle/+/location` | |
| `RABBITMQ_URL` | `amqp://guest:guest@localhost:5672/` | |
| `RABBITMQ_EXCHANGE` | `fleet.events` | |
| `RABBITMQ_GEOFENCE_QUEUE` | `geofence_alerts` | |
| `RABBITMQ_GEOFENCE_ROUTING_KEY` | `geofence.entry` | |
| `RABBITMQ_PREFETCH` | `10` | maksimal pesan belum di-ack di worker |
| `RABBITMQ_CONCURRENCY` | `1` | goroutine pemroses di worker (1 = urutan terjaga) |
| `VEHICLE_IDS` | `B1234XYZ` | bus emulator, pisahkan dengan koma |
| `PUBLISH_INTERVAL` | `2s` | bus emulator |
| `STEP_METERS` | `30` | jarak per pesan bus emulator |

## MQTT

Topic: `/fleet/vehicle/{vehicle_id}/location`

```json
{
  "vehicle_id": "B1234XYZ",
  "latitude": -6.2088,
  "longitude": 106.8456,
  "timestamp": 1715003456
}
```

Validasi (pesan yang tidak valid dibuang dan dicatat sebagai warning):
- JSON ketat: field yang tidak dikenal atau data sisa di belakang objek ditolak.
- Semua field wajib ada. `0` tetap dianggap koordinat yang valid.
- `vehicle_id` maksimal 32 karakter dan harus sama dengan `{vehicle_id}` di topic.
- `latitude` −90..90, `longitude` −180..180, dan `timestamp` (Unix detik) > 0.

Coba kirim manual:

```bash
docker compose exec mosquitto mosquitto_pub -t /fleet/vehicle/B1234XYZ/location \
  -m '{"vehicle_id":"B1234XYZ","latitude":-6.2088,"longitude":106.8456,"timestamp":1715003456}'
```

## API

Dokumentasi lengkap tersedia di Swagger UI: http://localhost:8080/swagger/index.html.

**Postman:** pilih *Import*, lalu pilih file [Fleet Management API.postman_collection.json](Fleet%20Management%20API.postman_collection.json). Collection ini memakai variabel `baseUrl` (http://localhost:8080). Sebagai alternatif, Swagger juga bisa di-import langsung dari `http://localhost:8080/swagger/doc.json`.

### Lokasi kendaraan

Format respons persis seperti di soal, tanpa envelope.

```bash
curl localhost:8080/vehicles/B1234XYZ/location
```
```json
{ "vehicle_id": "B1234XYZ", "latitude": -6.2088, "longitude": 106.8456, "timestamp": 1715003456 }
```

```bash
curl "localhost:8080/vehicles/B1234XYZ/history?start=1715000000&end=1715009999"
```
```json
[
  { "vehicle_id": "B1234XYZ", "latitude": -6.2088, "longitude": 106.8456, "timestamp": 1715003456 }
]
```

- `location`: lokasi dengan `timestamp` terbesar. Kalau belum ada data, respons 404.
- `history`: `start ≤ timestamp ≤ end` (Unix detik, inklusif), diurutkan dari yang terlama. Kalau tidak ada data, hasilnya `[]`. `start`/`end` yang hilang, bukan angka, atau `start > end` menghasilkan 400.

### Geofence (tambahan)

| Method | Path | Keterangan |
| --- | --- | --- |
| `POST` | `/geofences` | buat geofence (201). `radius_meters` default 50 |
| `GET` | `/geofences` | daftar geofence |
| `GET` | `/geofences/{id}` | detail geofence |
| `PUT` | `/geofences/{id}` | ubah geofence |
| `DELETE` | `/geofences/{id}` | hapus geofence (204) |

```bash
curl -X POST localhost:8080/geofences -H 'content-type: application/json' \
  -d '{"name":"Halte Sarinah","latitude":-6.1875,"longitude":106.8234,"radius_meters":50}'
```

Endpoint geofence membungkus respons dalam `{"data": ...}`. Kombinasi nama (tidak peka huruf besar/kecil) dan koordinat harus unik. Duplikat menghasilkan 409.

### Error

```json
{ "error": { "code": "VEHICLE_LOCATION_NOT_FOUND", "message": "vehicle location not found" } }
```

## Geofence dan RabbitMQ

### Deteksi

- Jarak dihitung dengan rumus Haversine di SQL. Tidak perlu PostGIS.
- Event dikirim **hanya saat masuk**, yaitu saat geofence kendaraan berubah dari tidak ada ke A, atau dari A ke B. Kendaraan yang diam di dalam radius tidak mengirim event berulang. Event keluar hanya dicatat di log.
- **Satu geofence per kendaraan.** Selama masih di dalam radius geofence sekarang, kendaraan tetap di geofence itu. Kalau sudah keluar, dipilih geofence terdekat. Aturan ini mencegah event bolak-balik saat dua halte saling tumpang tindih dan GPS bergeser di titik tengahnya. Contoh lengkapnya ada di [RFC.md](RFC.md#geofence-yang-berdekatan).
- Lokasi yang `timestamp`-nya lebih lama dari lokasi terakhir yang sudah diproses tetap disimpan ke riwayat, tetapi tidak mengubah state geofence.

### Aman untuk banyak replica

State setiap kendaraan disimpan di tabel `vehicle_states`, bukan di memori, supaya semua replica server melihat state yang sama. Setiap lokasi diproses dalam satu transaksi dengan **pessimistic lock** (`SELECT ... FOR UPDATE`) pada baris kendaraan tersebut. Replica lain yang memproses kendaraan yang sama menunggu sampai transaksi selesai, sehingga satu kali masuk hanya menghasilkan satu event.

Hal ini diuji dengan integration test dan uji end-to-end memakai dua server yang menerima pesan yang sama. Pada uji 5 bus × 342 pesan, jumlah event masuk sama persis dengan hitungan independen.

### Pesan RabbitMQ

- Exchange `fleet.events` (topic, durable).
- Queue `geofence_alerts` (durable), di-bind dengan routing key `geofence.entry`.
- Pesan persistent (`application/json`), dan server menunggu publisher confirm dari broker.

```json
{
  "vehicle_id": "B1234XYZ",
  "event": "geofence_entry",
  "location": { "latitude": -6.2088, "longitude": 106.8456 },
  "timestamp": 1715003456
}
```

Worker meng-ack pesan yang valid. Pesan yang tidak valid di-nack tanpa requeue. Server dan worker otomatis tersambung ulang kalau koneksi ke RabbitMQ terputus.

## Testing

```bash
make test                                          # unit test
DB_INTEGRATION=1 go test -race ./internal/...      # + integration test (perlu PostgreSQL yang sudah dimigrasi)
```

Integration test memakai geofence dan kendaraan khusus test, lalu menghapusnya setelah selesai. Cakupannya:
- pessimistic lock memblokir transaksi lain
- dua replica memproses kendaraan yang sama secara bersamaan
- kendaraan yang baru pertama kali terlihat
- state yang dibagi antar-replica

## Keterbatasan

- **Event bisa hilang kalau RabbitMQ mati.** Publish dilakukan setelah state di-commit. Kalau publish gagal, kegagalan dicatat sebagai error, tetapi event tidak dikirim ulang. Solusinya adalah outbox pattern.
- **Shared subscription MQTT belum dipakai.** Kalau server dijalankan lebih dari satu instance, setiap instance menerima semua pesan. Hasil deteksinya tetap benar berkat lock, tetapi setiap lokasi tersimpan sekali per instance. Untuk produksi, gunakan `$share/<group>/fleet/vehicle/+/location`.
- **Timestamp di masa depan belum ditolak.** Alat dengan jam yang salah ke depan membuat lokasi normal berikutnya dianggap telat untuk deteksi geofence.
- **Nama halte tidak ada di pesan RabbitMQ**, karena format pesan dibuat persis sesuai soal. Nama halte tercatat di log server (`geofence event`).

Detail desain lainnya ada di [RFC.md](RFC.md).
