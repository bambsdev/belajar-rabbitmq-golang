# 📚 Belajar RabbitMQ dengan Go

Dokumentasi lengkap pembelajaran tentang Message Queue menggunakan RabbitMQ dan bahasa pemrograman Go.

---

## 📋 Daftar Isi

1. [📖 Pengenalan RabbitMQ](#-pengenalan-rabbitmq)
2. [🛠️ Teknologi yang Digunakan](#️-teknologi-yang-digunakan)
3. [🏗️ Struktur Project](#-struktur-project)
4. [🔌 Koneksi ke RabbitMQ](#-koneksi-ke-rabbitmq)
5. [📤 Mengirim Pesan (Publishing)](#-mengirim-pesan-publishing)
6. [📥 Menerima Pesan (Consuming)](#-menerima-pesan-consuming)
7. [🔄 Konsep-Konsep Penting](#-konsep-konsep-penting)
8. [⚙️ Konfigurasi dan Setup](#️-konfigurasi-dan-setup)
9. [🎯 Kesimpulan](#-kesimpulan)

---

## 📖 Pengenalan RabbitMQ

### Apa itu RabbitMQ?

RabbitMQ adalah **message broker** (perantara pesan) yang bersifat open-source dan reliable. Aplikasi dapat berkomunikasi satu sama lain dengan mengirim dan menerima pesan melalui RabbitMQ tanpa perlu tahu detail satu sama lain.

### Mengapa Menggunakan Message Queue?

- **Decoupling**: Memisahkan sender dan receiver agar tidak bergantung langsung
- **Asynchronous Communication**: Komunikasi tidak sinkron, aplikasi bisa melanjutkan pekerjaan lain sambil menunggu respon
- **Load Balancing**: Distribusi beban kerja antar multiple workers
- **Reliability**: Pesan tidak hilang meskipun aplikasi down (tersimpan di RabbitMQ)
- **Scalability**: Mudah menambah workers tanpa mengubah producer

---

## 🛠️ Teknologi yang Digunakan

### Library & Dependencies

| Komponen       | Versi   | Fungsi                        |
| -------------- | ------- | ----------------------------- |
| **Go**         | 1.25.5  | Runtime/bahasa pemrograman    |
| **amqp091-go** | v1.10.0 | Client library untuk RabbitMQ |
| **RabbitMQ**   | -       | Message broker server         |

### Library Install

Untuk instalasi library AMQP Go, gunakan perintah:

```bash
go get github.com/rabbitmq/amqp091-go
```

---

## 🏗️ Struktur Project

```
belajar-rabbitmq-golang/
├── go.mod                    # File konfigurasi Go module
├── send/
│   └── send.go              # Script untuk MENERIMA pesan dari queue
└── receive/
    └── receive.go           # Script untuk MENGIRIM pesan ke exchange
```

### Penjelasan File

- **go.mod**: Mendefinisikan module dan dependencies project
- **send/send.go**: Consumer - aplikasi yang menerima/mengkonsumsi pesan dari queue
- **receive/receive.go**: Producer - aplikasi yang menghasilkan/publish pesan ke exchange

---

## 🔌 Koneksi ke RabbitMQ

### Membuat Koneksi

Langkah pertama dalam berkomunikasi dengan RabbitMQ adalah membuat koneksi dengan menggunakan string connection URI:

```
amqp://username:password@hostname:port/vhost
```

Contoh yang digunakan:

- **Username**: ibrohim
- **Password**: ibrohim
- **Host**: localhost
- **Port**: 5672 (default AMQP port)
- **Vhost**: "/" (default)

### Closing Connection

Penting untuk menutup koneksi dengan menggunakan `defer conn.Close()` untuk memastikan resource dibersihkan dengan benar.

---

## 📤 Mengirim Pesan (Publishing)

### Proses Publishing (receive.go)

Publishing adalah proses mengirim pesan ke RabbitMQ melalui sebuah **exchange**. Alurnya:

1. **Koneksi ke RabbitMQ** dan buka channel
2. **Siapkan message** dengan header dan body
3. **Publish** message ke exchange dengan routing key
4. RabbitMQ akan route pesan ke queue yang sesuai berdasarkan binding rules

### Message Structure

Pesan yang dikirim memiliki struktur:

```
Message {
  Headers: {
    "sample": "value",
    "type": "report",
    "format": "pdf"
  },
  Body: []byte("isi pesan")
}
```

### Publishing Parameters

```go
PublishWithContext(
  ctx,                          // Context dengan timeout
  "events",                      // Exchange name
  "costumers.events.new",       // Routing key
  false,                         // Mandatory
  false,                         // Immediate
  msg                           // Message object
)
```

**Penjelasan**:

- **Context**: Menentukan timeout berapa lama proses publish boleh berlangsung
- **Exchange**: Nama exchange tujuan pesan
- **Routing Key**: Pola routing untuk menentukan queue mana yang akan menerima pesan
- **Mandatory**: Jika true, pesan harus diterima minimal oleh 1 queue
- **Immediate**: Jika true, pesan harus diterima oleh consumer yang sudah listening

### Timeout Context

```go
ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
defer cancel()
```

Context dengan timeout 5 detik memastikan operasi publish tidak menunggu lebih lama dari batas waktu yang ditentukan.

---

## 📥 Menerima Pesan (Consuming)

### Proses Consuming (send.go)

Consuming adalah proses menerima pesan dari **queue**. Alurnya:

1. **Koneksi ke RabbitMQ** dan buka channel
2. **Subscribe ke queue** dengan consumer tag
3. **Loop** untuk menerima setiap pesan yang masuk
4. **Process** pesan sesuai kebutuhan bisnis

### Consuming Parameters

```go
ConsumeWithContext(
  ctx,               // Context untuk operasi
  "all_massages",    // Queue name
  "Bebas",           // Consumer tag
  true,              // Auto-acknowledge
  false,             // Exclusive
  false,             // NoLocal
  false,             // NoWait
  nil                // Arguments
)
```

**Penjelasan**:

- **Queue Name**: Nama queue yang di-subscribe
- **Consumer Tag**: Identifier untuk consumer ini (gunakan untuk tracking)
- **Auto-acknowledge**: `true` = pesan otomatis di-ack setelah diterima, `false` = manual acknowledgement
- **Exclusive**: Jika true, hanya consumer ini yang bisa access queue
- **NoLocal**: Jika true, consumer tidak menerima pesan dari producer di connection yang sama
- **NoWait**: Jika true, server tidak mengirim response befor starting consuming
- **Arguments**: Map tambahan untuk queue-specific declarations

### Message Processing

Setiap pesan yang diterima dapat diakses melalui properti:

- **msg.RoutingKey**: Routing key yang digunakan saat publishing
- **msg.Body**: Konten/payload pesan dalam bentuk byte array
- **msg.Headers**: Metadata pesan
- **msg.DeliveryTag**: ID unik untuk acknowledgement

---

## 🔄 Konsep-Konsep Penting

### 1️⃣ Exchange

**Exchange** adalah entity di RabbitMQ yang:

- Menerima pesan dari producer
- Membaca routing key dan header
- Forward pesan ke queue yang sesuai berdasarkan binding rules

**Tipe Exchange**:

- **Direct**: Pesan dikirim ke queue dengan routing key exact match
- **Topic**: Pesan dikirim ke queue yang binding key-nya cocok dengan pattern routing key
- **Fanout**: Broadcast pesan ke semua queue yang di-bind
- **Headers**: Routing berdasarkan message headers

**Dalam project ini**: Menggunakan **Topic Exchange** bernama "events"

### 2️⃣ Queue

**Queue** adalah:

- Buffer tempat pesan disimpan
- Diakses oleh consumer secara FIFO (First In First Out)
- Dapat menyimpan pesan meskipun consumer down

Dalam project ini: Queue bernama "all_massages"

### 3️⃣ Routing Key

**Routing Key** adalah string yang menentukan kemana pesan harus diroute.

Contoh:

- "customers.events.new" - pesan tentang customer baru
- "customers.events.update" - pesan tentang update customer
- "orders.payment.completed" - pesan tentang pembayaran order

Dengan **Topic Exchange**, pattern matching menggunakan:

- `*` = matches satu kata
- `#` = matches nol atau lebih kata

Contoh binding key:

- "customers.\*" - match semua event customer
- "_.events._" - match events di tengah
- "#.update" - match yang diakhiri update

### 4️⃣ Binding

**Binding** adalah relasi antara exchange dan queue:

- Mendefisikan routing rule
- Apakah message dari exchange akan masuk ke queue
- Menggunakan binding key untuk matching

### 5️⃣ Consumer Tag

Identifier untuk consumer connection yang membantu:

- Tracking consumer aktif
- Cancel subscription tertentu
- Management dan monitoring

Contoh dalam project: "Bebas" adalah consumer tag

### 6️⃣ Acknowledgement

**Acknowledgement (Ack)** adalah konfirmasi dari consumer ke RabbitMQ bahwa pesan sudah diproses.

Dua mode:

- **Auto-ack** (true): Pesan langsung dianggap processed tanpa manual ack
- **Manual-ack** (false): Consumer harus explicit memanggil Ack/Nack

**Keuntungan manual-ack**:

- Jika consumer crash, pesan bisa di-redeliver ke consumer lain
- Memastikan pesan benar-benar processed

---

## ⚙️ Konfigurasi dan Setup

### Prerequisites

1. **Go** versi 1.25.5 atau lebih baru
2. **RabbitMQ** server running di localhost:5672
3. **Username/Password**: ibrohim / ibrohim (sesuai konfigurasi)

### Setup RabbitMQ

Jika belum ada RabbitMQ, install dengan Docker:

```bash
docker run -d --name rabbitmq \
  -p 5672:5672 \
  -p 15672:15672 \
  -e RABBITMQ_DEFAULT_USER=ibrohim \
  -e RABBITMQ_DEFAULT_PASS=ibrohim \
  rabbitmq:latest
```

### Menjalankan Project

1. **Install dependencies**:

   ```bash
   go mod download
   ```

2. **Jalankan consumer (receiver)** di terminal 1:

   ```bash
   cd send
   go run send.go
   ```

   Aplikasi akan menunggu pesan dari queue "all_massages"

3. **Jalankan producer (sender)** di terminal 2:

   ```bash
   cd receive
   go run receive.go
   ```

   Aplikasi akan mengirim satu pesan ke exchange "events"

4. **Output**: Consumer akan menampilkan:
   ```
   Routing Key: costumers.events.new
   Body: ini adalah pesan dari golang ke exchange topic
   ```

### Error Handling

Fungsi `failOnError` yang digunakan:

```go
func failOnError(err error, msg string) {
    if err != nil {
        log.Panicf("%s: %s", msg, err)
    }
}
```

**Fungsi ini**:

- Mengecek apakah ada error
- Log pesan error dan berhenti jika ada error
- Memastikan aplikasi tidak berjalan dengan setup yang salah

### Common Issues

| Error                           | Penyebab                      | Solusi                                |
| ------------------------------- | ----------------------------- | ------------------------------------- |
| "Failed to connect to RabbitMQ" | RabbitMQ server tidak running | Start RabbitMQ server                 |
| "403 ACCESS-REFUSED"            | Username/password salah       | Check credentials di connection URI   |
| "NOT-FOUND"                     | Exchange/queue tidak ada      | Pastikan sudah declare exchange/queue |
| "Failed to publish a message"   | Timeout publish               | Check connection, increase timeout    |

---

## 🎯 Kesimpulan

### Yang Telah Dipelajari

✅ **Fundamental RabbitMQ**:

- Konsep message broker dan message queue
- Keunggulan menggunakan message queue dalam arsitektur sistem

✅ **Implementasi dengan Go**:

- Menggunakan library `amqp091-go` untuk komunikasi
- Connection management dengan proper resource cleanup
- Context usage untuk timeout control

✅ **Publishing Messages**:

- Mengirim pesan ke exchange dengan routing key
- Menyertakan headers dan body di pesan
- Publishing dengan context timeout

✅ **Consuming Messages**:

- Menerima pesan dari queue secara kontinyu
- Processing pesan sesuai kebutuhan
- Mengakses routing key dan body pesan

✅ **Konsep Arsitektur**:

- Exchange, Queue, dan Binding
- Topic exchange pattern
- Routing key dan pattern matching
- Consumer tag dan acknowledgement

### Next Steps untuk Pembelajaran Lebih Lanjut

📌 **Intermediate Topics**:

- Implement manual acknowledgement untuk better reliability
- Error handling dengan retry logic
- Dead Letter Queue (DLQ) untuk pesan yang gagal
- Multiple consumers dan worker distribution

📌 **Advanced Topics**:

- RPC pattern dengan RabbitMQ
- Message priority dan expiration
- Transaction dan publisher confirms
- Clustering dan high availability

📌 **Production Ready**:

- Connection pooling
- Graceful shutdown
- Monitoring dan metrics
- Load balancing dengan multiple brokers

---

**Happy Learning! 🚀**
