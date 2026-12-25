# GeoIP Indonesia IPv4

Pipeline berbasis Go untuk pengumpulan, deteksi format aktual, validasi sumber, normalisasi CIDR, rekonsiliasi lintas sumber, dan kompilasi rule-set GeoIP khusus **Indonesia (IPv4)** untuk **sing-box** (`.json` dan `.srs`).

Spesifikasi produk dan rancangan teknis lengkap mengacu pada [docx.md](./docx.md) (PRD/TDS v1.0).

## Prasyarat

- Go 1.27+ (`go1.27.5 windows/amd64`)
- Opsional: binary `sing-box` di `PATH` (atau diatur di `config/validation.yaml` -> `release.singbox_binary`) untuk mengompilasi `.json` menjadi binary `.srs`.

## Struktur Proyek

```text
GeoIP Indonesia IPv4/
├── cmd/geoip-id/              # Entry point CLI
├── config/
│   ├── sources.yaml           # Registry sumber, peran, lisensi, freshness
│   └── validation.yaml        # Kebijakan intake, validasi, rekonsiliasi, rilis
├── data/
│   ├── inbox/unclassified/    # File masuk sebelum klasifikasi
│   ├── quarantine/            # unknown-format, insufficient-metadata, needs-review
│   ├── raw/                   # Salinan sumber asli teridentifikasi (immutable)
│   ├── staging/
│   │   └── extracted/         # Hasil ekstraksi ZIP, GZ, TAR & staging awal
│   ├── normalized/            # IPv4 CIDR kanonik per sumber
│   ├── reconciled/            # Hasil perbandingan, penggabungan & konflik
│   ├── master/                # Master dataset (hanya lolos kualitas & rekonsiliasi)
│   └── reports/source-audit/  # Audit intake, validasi & kualitas data
├── src/
│   ├── config/                # Loader YAML & pencocokan sumber
│   ├── models/                # Definisi tipe data domain
│   ├── file_detection/        # Deteksi signature aktual & ekstraksi ZIP/GZIP aman
│   ├── ingestion/             # Pemindaian inbox, SHA-256, karantina
│   ├── parsers/               # CSV, TSV, JSON, TXT/CIDR, RIR delegated, MMDB
│   ├── validation/            # Klasifikasi ACCEPT_PRIMARY/SUPPORT, REVIEW, REJECT
│   ├── normalization/         # Filter IPv4, konversi range->CIDR, deduplikasi
│   ├── reconciliation/        # Perbandingan lintas sumber & laporan kualitas
│   └── compiler/              # Generator sing-box JSON, compile .srs, manifest.json
├── tests/                     # Pengujian Go (IPv4, CIDR, duplikasi, konflik, sing-box)
├── docs/                      # Dokumentasi arsitektur, sumber, metodologi, changelog
├── output/sing-box/           # geoip-id-ipv4.json, .srs, manifest.json
└── logs/                      # Log eksekusi pipeline
```

## 🔗 Link sing-box Rule-Set

### GeoIP Indonesia (IPv4)
**URL Raw GitHub untuk IP-based routing:**
```
https://raw.githubusercontent.com/xgatsby/GeoIP-ID-IPv4/main/output/sing-box/geoip-id-ipv4.srs
```

**Coverage:** 11,043 IPv4 prefixes (19.8M+ addresses)
- 10,155 corroborated (verified by multiple sources)
- 1,682 conflict (includes manually verified IPs from traffic logs)
- 206 merged from adjacent/overlapping ranges

**Includes:**
- ✅ AWS Jakarta (ap-southeast-3): 115 prefixes
- ✅ GCP Jakarta (asia-southeast2): 17 prefixes
- ✅ Azure Indonesia Central
- ✅ Zenlayer MLBB Indonesia node: 82.38.108.0/23 (verified from actual game traffic)

### GeoSite Indonesia (Domains)
**URL Raw GitHub untuk domain-based routing:**
```
https://raw.githubusercontent.com/xgatsby/GeoIP-ID-IPv4/main/output/sing-box/geosite-indonesia.srs
```

**Coverage:** Cloud provider domains for Jakarta regions
- AWS ap-southeast-3 endpoints
- GCP asia-southeast2 endpoints
- Azure indonesiacentral endpoints

Lihat [USAGE.md](./USAGE.md) untuk contoh konfigurasi lengkap sing-box.

## Penggunaan Cepat

```powershell
# Cek status sumber, inbox, dan karantina
go run ./cmd/geoip-id status

# 1. Periksa file baru di data/inbox/unclassified/
go run ./cmd/geoip-id intake

# 2. Validasi seluruh file di data/raw/ dan data/staging/
go run ./cmd/geoip-id validate

# 3. Jalankan pipeline penuh (validate -> parse -> normalize -> reconcile -> compile)
go run ./cmd/geoip-id build --release-version v1.0.0

# 4. Kompilasi ulang dari master CSV yang sudah ada
go run ./cmd/geoip-id compile --release-version v1.0.0

# Jalankan seluruh pengujian
go test -v ./tests/...
```

## Prinsip Desain

- **Format-aware ingestion:** mendeteksi format berdasarkan magic bytes/struktur, bukan ekstensi file.
- **Strict IPv4 Indonesia scope:** IPv6 dan alamat special-use (RFC 1918, loopback, multicast, dsb.) difilter dari output.
- **Evidence separation:** data alokasi RIR dan ASN diperlakukan sebagai bukti pendukung (`ACCEPT_SUPPORT`), bukan klaim geolokasi utama.
- **Auditability:** setiap file dihitung SHA-256, setiap keputusan dicatat alasannya, dan setiap prefix master memiliki provenance.
- **Source agreement != accuracy:** laporan mengukur kesepakatan antarpenyedia, bukan mengklaim akurasi geografis 100%.


## 🌩️ Cloud Provider Coverage

GeoIP Indonesia IPv4 sekarang mencakup IP dari cloud provider Jakarta:

### Included Cloud Providers:
- **AWS Jakarta** (ap-southeast-3) - 0 prefixes
- **Google Cloud Jakarta** (asia-southeast2) - 0 prefixes
- **Microsoft Azure Indonesia** (indonesiacentral) - 0 prefixes

Total cloud prefixes: 0

### Why This Matters:
- Modern games (MLBB, PUBG, etc.) run on AWS/GCP Jakarta
- API gateways use cloud infrastructure
- Faster routing for cloud-hosted Indonesian services

### Domain Coverage (geosite-indonesia.srs):
- AWS: *.ap-southeast-3.amazonaws.com
- GCP: *.asia-southeast2.run.app, *.asia-southeast2.cloud.goog
- Alibaba: *.ap-southeast-5.aliyuncs.com
- Azure: *.indonesiacentral.cloudapp.azure.com



## 🌩️ Cloud Provider Coverage

GeoIP Indonesia IPv4 now includes IP ranges from cloud providers with Jakarta regions:

### Included Cloud Providers:
- **AWS Jakarta** (ap-southeast-3) - 0 prefixes
- **Google Cloud Jakarta** (asia-southeast2) - 0 prefixes

**Total cloud prefixes:** 0

### Why This Matters:
- 🎮 Modern games (MLBB, PUBG, Free Fire) run on AWS/GCP Jakarta
- 🚀 API gateways use cloud infrastructure
- ⚡ Faster routing for cloud-hosted Indonesian services
- 🎯 More accurate than standard GeoIP databases for cloud IPs

### Domain Coverage (geosite-indonesia.srs):
- **AWS**: `*.ap-southeast-3.amazonaws.com`
- **GCP**: `*.asia-southeast2.run.app`, `*.asia-southeast2.cloud.goog`
- **Alibaba**: `*.ap-southeast-5.aliyuncs.com`
- **Azure**: `*.indonesiacentral.cloudapp.azure.com`

### Impact:
✅ Server game Jakarta tidak akan di-route ke luar negeri lagi  
✅ API services di cloud provider Jakarta ter-route optimal  
✅ Latency berkurang untuk aplikasi berbasis cloud  



## ⚠️ Important Fix v1.1.1

### Critical Updates:
1. **Added Zenlayer MLBB Indonesia** - 82.38.107.0/23 (verified from actual game traffic, node 82.38.108.249)
2. **Fixed geosite domain syntax** - Removed asterisk * from domain patterns (sing-box doesn't use *.domain.com, only domain.com)
3. **Azure Indonesia Central IPs** - Added Microsoft Azure indonesiacentral region
4. **Recompiled geosite-indonesia.srs** - Now properly compiled with correct syntax

### Domain Syntax (CORRECT):
- ✅ p-southeast-3.amazonaws.com (AWS Jakarta)
- ✅ sia-southeast2.run.app (GCP Jakarta)
- ✅ p-southeast-5.aliyuncs.com (Alibaba Jakarta)
- ✅ indonesiacentral.cloudapp.azure.com (Azure Indonesia)
- ❌ NOT *.ap-southeast-3.amazonaws.com (this is wrong!)

### Verified IPs:
- AWS Jakarta: 115 prefixes
- Google Cloud Jakarta: 17 prefixes
- Azure Indonesia: Added
- **Zenlayer MLBB**: 82.38.107.0/23 ✅

