# Cara Menggunakan GeoIP Indonesia IPv4 dengan sing-box

## Link Raw GitHub

### 1. GeoIP Indonesia (IPv4)
**URL untuk IP-based routing:**
```
https://raw.githubusercontent.com/xgatsby/GeoIP-ID-IPv4/main/output/sing-box/geoip-id-ipv4.srs
```

### 2. GeoSite Indonesia (Domains)
**URL untuk domain-based routing:**
```
https://raw.githubusercontent.com/xgatsby/GeoIP-ID-IPv4/main/output/sing-box/geosite-indonesia.srs
```

## Konfigurasi sing-box

### 1. Tambahkan di bagian `route.rule_set`

```json
{
  "route": {
    "rule_set": [
      {
        "type": "remote",
        "tag": "geoip-id",
        "format": "binary",
        "url": "https://raw.githubusercontent.com/xgatsby/GeoIP-ID-IPv4/main/output/sing-box/geoip-id-ipv4.srs",
        "download_detour": "direct"
      },
      {
        "type": "remote",
        "tag": "geosite-id",
        "format": "binary",
        "url": "https://raw.githubusercontent.com/xgatsby/GeoIP-ID-IPv4/main/output/sing-box/geosite-indonesia.srs",
        "download_detour": "direct"
      }
    ]
  }
}
```

### 2. Gunakan dalam rules

```json
{
  "route": {
    "rules": [
      {
        "rule_set": "geoip-id",
        "outbound": "direct"
      },
      {
        "rule_set": "geosite-id",
        "outbound": "direct"
      }
    ]
  }
}
```

## Contoh Konfigurasi Lengkap

```json
{
  "log": {
    "level": "info"
  },
  "dns": {
    "servers": [
      {
        "tag": "google",
        "address": "8.8.8.8"
      }
    ]
  },
  "inbounds": [
    {
      "type": "mixed",
      "tag": "mixed-in",
      "listen": "127.0.0.1",
      "listen_port": 2080
    }
  ],
  "outbounds": [
    {
      "type": "direct",
      "tag": "direct"
    },
    {
      "type": "block",
      "tag": "block"
    }
  ],
  "route": {
    "rule_set": [
      {
        "type": "remote",
        "tag": "geoip-id",
        "format": "binary",
        "url": "https://raw.githubusercontent.com/xgatsby/GeoIP-ID-IPv4/main/output/sing-box/geoip-id-ipv4.srs",
        "download_detour": "direct"
      }
    ],
    "rules": [
      {
        "rule_set": "geoip-id",
        "outbound": "direct"
      },
      {
        "outbound": "direct"
      }
    ]
  }
}
```

## Informasi Dataset

- **Target Country**: Indonesia (ID)
- **IP Version**: IPv4 Only
- **Total Prefixes**: 10,155
- **Total IPv4 Addresses**: 19,819,604
- **Build Version**: v1.0.0-id-20261224

### Sumber Data:
1. **PRIMARY**: IPinfo Country Database (ipinfo_lite.mmdb) - Build 2026-12-23
2. **SECONDARY**: DB-IP Country Lite (ip-to-country-20261223.csv) - Build 2026-12-23

## Update Rule-Set

Rule-set ini akan otomatis di-update oleh sing-box sesuai dengan interval yang dikonfigurasi. Untuk memaksa update manual:

```bash
# Restart sing-box
systemctl restart sing-box

# Atau hapus cache (Linux)
rm -rf /var/lib/sing-box/cache/

# Atau hapus cache (Windows)
# Hapus folder cache di direktori sing-box Anda
```

## Verifikasi

Setelah menambahkan rule-set, Anda bisa verifikasi dengan:

1. Cek log sing-box saat startup
2. Test koneksi ke IP Indonesia
3. Pastikan rule-set ter-download dengan sukses

## Troubleshooting

### Error: "failed to download rule-set"
- Pastikan koneksi internet aktif
- Periksa URL sudah benar
- Coba akses URL secara manual di browser

### Error: "invalid rule-set format"
- Pastikan menggunakan `"format": "binary"` bukan `"format": "source"`
- File .srs adalah format binary sing-box

### Rule tidak bekerja
- Periksa urutan rules (rule_set harus didefinisikan sebelum digunakan)
- Pastikan tag rule_set cocok dengan yang digunakan di rules
- Cek log sing-box untuk error messages

## Link Terkait

- Repository: https://github.com/xgatsby/GeoIP-ID-IPv4
- sing-box Documentation: https://sing-box.sagernet.org/
- Rule-set Format: https://sing-box.sagernet.org/configuration/route/rule-set/

## Update Frequency

Rule-set ini di-update berdasarkan kebutuhan saat ada:
- Dataset sumber baru
- Perubahan signifikan pada prefix Indonesia
- Bug fixes atau improvements

Pantau repository untuk update terbaru.
